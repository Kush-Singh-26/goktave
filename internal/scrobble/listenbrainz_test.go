package scrobble

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestSubmitSendsSingleListen(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Token secret-token" {
			t.Errorf("authorization header = %q", r.Header.Get("Authorization"))
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("bad payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &ListenBrainz{Token: "secret-token", Base: srv.URL}
	started := time.Unix(1_700_000_000, 0)
	err := client.Submit(context.Background(),
		provider.Track{Title: "Song", Artist: "Band", Album: "Record"}, started)
	if err != nil {
		t.Fatal(err)
	}

	if got["listen_type"] != "single" {
		t.Fatalf("listen_type = %v", got["listen_type"])
	}
	payload, _ := got["payload"].([]any)
	if len(payload) != 1 {
		t.Fatalf("payload has %d listens", len(payload))
	}
	listen := payload[0].(map[string]any)
	if listen["listened_at"] != float64(started.Unix()) {
		t.Fatalf("listened_at = %v", listen["listened_at"])
	}
	meta := listen["track_metadata"].(map[string]any)
	if meta["track_name"] != "Song" || meta["artist_name"] != "Band" || meta["release_name"] != "Record" {
		t.Fatalf("metadata = %v", meta)
	}
}

func TestSubmitRequiresToken(t *testing.T) {
	client := &ListenBrainz{}
	if err := client.Submit(context.Background(), provider.Track{Title: "x"}, time.Now()); err == nil {
		t.Fatal("expected an error without a token")
	}
}

func TestValidateTokenReturnsUser(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"valid":true,"user_name":"kush"}`)
	}))
	defer srv.Close()

	client := &ListenBrainz{Token: "t", Base: srv.URL}
	user, err := client.ValidateToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user != "kush" {
		t.Fatalf("user = %q", user)
	}
}
