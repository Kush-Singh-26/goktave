package engine

import (
	"context"
	"errors"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func (e *DefaultEngine) saveState() {
	if e.currentTrack != nil {
		if err := e.db.SaveState("last_track", e.currentTrack); err != nil {
			logger.L.Warn("failed to save last track state", "err", err)
		}
	}
}

func (e *DefaultEngine) loadState() {
	var t provider.Track
	if err := e.db.GetState("last_track", &t); err == nil {
		trackCopy := t
		e.currentTrack = &trackCopy
	}
}

// Search queries the provider and enriches results with local metadata.
func (e *DefaultEngine) Search(ctx context.Context, query string) ([]provider.Track, error) {
	logger.L.Debug("Engine search", "query", query)
	if err := e.db.AddSearch(query); err != nil {
		logger.L.Warn("failed to record search query", "err", err)
	}
	tracks, err := e.provider.Search(ctx, query)
	if err == nil {
		for i, t := range tracks {
			// Enrich with local info if available
			if dbTrack, err := e.db.GetTrack(t.VideoID); err == nil {
				tracks[i].LocalPath = dbTrack.LocalPath
				// Also sync other metadata like like status if we want,
				// but results view handles it via e.IsLiked
			}
			if err := e.db.SaveTrack(tracks[i]); err != nil {
				logger.L.Warn("failed to save track metadata", "err", err)
			}
		}
	}
	return tracks, err
}

// GetSuggestions returns search suggestions from the provider for the given input.
func (e *DefaultEngine) GetSuggestions(ctx context.Context, input string) ([]string, error) {
	return e.provider.GetSuggestions(ctx, input)
}

// Prev restarts the current track or plays the previous track from history.
func (e *DefaultEngine) Prev() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// If playing for more than 3 seconds, just restart
	if e.currentTrack != nil && time.Since(e.currentTrackStart) > 3*time.Second {
		return e.playLocked(*e.currentTrack, false)
	}

	// Read history from DB instead of maintaining an in-memory copy
	history, err := e.db.GetHistory(2)
	if err != nil || len(history) == 0 {
		return errors.New("No previous track in history")
	}

	// Find the previous track (skip current track if it's the most recent)
	var prev provider.Track
	if len(history) >= 2 && e.currentTrack != nil && history[0].VideoID == e.currentTrack.VideoID {
		prev = history[1]
	} else {
		prev = history[0]
	}

	if e.currentTrack != nil {
		e.queue = append([]provider.Track{*e.currentTrack}, e.queue...)
	}

	return e.playLockedAfterEnd(prev, false, db.PlaybackEndPrevious)
}

// GetHistory returns the most recently played tracks, up to the given limit.
func (e *DefaultEngine) GetHistory(limit int) ([]provider.Track, error) {
	return e.db.GetHistory(limit)
}

// GetSearchHistory returns the most recent search queries, up to the given limit.
func (e *DefaultEngine) GetSearchHistory(limit int) ([]string, error) {
	return e.db.GetSearchHistory(limit)
}
