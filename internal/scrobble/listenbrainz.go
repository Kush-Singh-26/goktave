// Package scrobble submits listens to ListenBrainz.
package scrobble

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

const apiBase = "https://api.listenbrainz.org/1"

// ListenBrainz submits single listens with a user token.
type ListenBrainz struct {
	Token  string
	Client *http.Client
	Base   string // defaults to the public API
}

// Submit records one listen. listenedAt should be when playback started.
func (l *ListenBrainz) Submit(ctx context.Context, track provider.Track, listenedAt time.Time) error {
	if l.Token == "" {
		return fmt.Errorf("listenbrainz: no token")
	}
	meta := map[string]any{
		"track_name":  track.Title,
		"artist_name": track.Artist,
	}
	if track.Album != "" {
		meta["release_name"] = track.Album
	}
	payload := map[string]any{
		"listen_type": "single",
		"payload": []map[string]any{{
			"listened_at":    listenedAt.Unix(),
			"track_metadata": meta,
		}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.base()+"/submit-listens", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token "+l.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := l.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("listenbrainz: %s: %s", resp.Status, bytes.TrimSpace(msg))
	}
	return nil
}

// ValidateToken returns the ListenBrainz user name for the token.
func (l *ListenBrainz) ValidateToken(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.base()+"/validate-token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Token "+l.Token)

	resp, err := l.client().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var out struct {
		Valid    bool   `json:"valid"`
		UserName string `json:"user_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if !out.Valid {
		return "", fmt.Errorf("listenbrainz rejected the token")
	}
	return out.UserName, nil
}

func (l *ListenBrainz) base() string {
	if l.Base != "" {
		return l.Base
	}
	return apiBase
}

func (l *ListenBrainz) client() *http.Client {
	if l.Client != nil {
		return l.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}
