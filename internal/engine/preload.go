package engine

import (
	"context"

	"github.com/Kush-Singh-26/goktave/internal/logger"
)

// IsPreloading reports whether a preload is currently in progress.
func (e *DefaultEngine) IsPreloading() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.isPreloading
}

// HasPreloaded reports whether the next track has already been preloaded.
func (e *DefaultEngine) HasPreloaded(id string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.preloadID == id && e.preloadURL != ""
}

// Preload fetches the stream URL for the next track in the queue in the background.
func (e *DefaultEngine) Preload() {
	e.mu.Lock()
	if e.isPreloading || len(e.queue) == 0 {
		e.mu.Unlock()
		return
	}

	nextTrack := e.queue[0]
	// Check if this track is already preloaded
	if e.preloadID == nextTrack.VideoID && e.preloadURL != "" {
		e.mu.Unlock()
		return
	}

	e.isPreloading = true
	e.mu.Unlock()

	logger.L.Debug("Engine preloading next track", "title", nextTrack.Title)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), e.cfg.PreloadTimeout)
		defer cancel()

		urlInfo, err := e.extractor.Extract(ctx, nextTrack.VideoID)

		e.mu.Lock()
		defer e.mu.Unlock()

		e.isPreloading = false

		if err != nil {
			logger.L.Error("failed to preload track", "err", err)
			return
		}

		e.preloadID = nextTrack.VideoID
		e.preloadURL = urlInfo.URL
		e.preloadACodec = urlInfo.ACodec
		e.preloadABR = urlInfo.ABR
		logger.L.Info("preload successful", "title", nextTrack.Title)
	}()
}
