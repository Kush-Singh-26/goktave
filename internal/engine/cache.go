package engine

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
	"github.com/Kush-Singh-26/goktave/internal/thumbnail"
)

// thumbCachePrefix marks cached art as native half-block output, so
// stale ascii-image-converter entries from older versions regenerate.
const thumbCachePrefix = "hb:"

// GetThumbnailArt renders the track's thumbnail as ASCII art with the given width.
func (e *DefaultEngine) GetThumbnailArt(track provider.Track, cols int) (string, error) {
	if track.ThumbURL == "" {
		return "", nil
	}

	// Try to get from DB first to see if we have it cached for this size
	t, err := e.db.GetTrack(track.VideoID)
	if err == nil && strings.HasPrefix(t.ThumbASCII, thumbCachePrefix) && t.ThumbWidth == cols {
		return strings.TrimPrefix(t.ThumbASCII, thumbCachePrefix), nil
	}

	// Not cached or size changed, generate it
	art, err := thumbnail.Render(track.ThumbURL, cols)
	if err != nil {
		return "", err
	}

	// Update track metadata and save to DB
	track.ThumbASCII = thumbCachePrefix + art
	track.ThumbWidth = cols
	if err := e.db.SaveTrack(track); err != nil {
		logger.L.Warn("failed to save thumbnail cache", "err", err)
	}

	return art, nil
}

// GetTrack returns the stored metadata for the given video ID.
func (e *DefaultEngine) GetTrack(videoID string) (*provider.Track, error) {
	return e.db.GetTrack(videoID)
}

// GetDownloadedTracks returns all tracks that have a local audio file on disk.
func (e *DefaultEngine) GetDownloadedTracks() ([]provider.Track, error) {
	return e.db.GetDownloadedTracks()
}

// DeleteDownload removes the local audio file for the given track.
func (e *DefaultEngine) DeleteDownload(videoID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	track, err := e.db.GetTrack(videoID)
	if err != nil {
		return err
	}

	if track.LocalPath != "" {
		if err := os.Remove(track.LocalPath); err != nil {
			logger.L.Warn("failed to remove downloaded file", "path", track.LocalPath, "err", err)
		}
		track.LocalPath = ""
		return e.db.SaveTrack(*track)
	}
	return nil
}

// ClearCache removes all locally cached audio files and lyrics from disk.
func (e *DefaultEngine) ClearCache() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	tracks, err := e.db.GetDownloadedTracks()
	if err != nil {
		return err
	}

	for _, t := range tracks {
		if t.LocalPath != "" {
			if err := os.Remove(t.LocalPath); err != nil {
				logger.L.Warn("failed to remove cached file", "path", t.LocalPath, "err", err)
			}
			t.LocalPath = ""
			if err := e.db.SaveTrack(t); err != nil {
				logger.L.Warn("failed to update track after cache clear", "err", err)
			}
		}
	}

	// Also clear any remaining files in the cache dir just in case
	files, _ := filepath.Glob(filepath.Join(e.cfg.AudioCacheDir, "*"))
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			logger.L.Warn("failed to remove stale cache file", "path", f, "err", err)
		}
	}

	return nil
}

// GetCacheSize returns the total size in bytes of all cached audio files.
func (e *DefaultEngine) GetCacheSize() int64 {
	return e.getCacheSize()
}
