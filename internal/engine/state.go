package engine

import (
	"fmt"
	"strings"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

// GetCurrentTrack returns a copy of the track currently being played, or nil.
func (e *DefaultEngine) GetCurrentTrack() *provider.Track {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.currentTrack == nil {
		return nil
	}
	// Return a copy: the UI reads this lock-free while engine goroutines
	// mutate fields of the stored track.
	t := *e.currentTrack
	return &t
}

// GetAudioQuality returns a short source-quality label for the Now Playing
// view (e.g. "OPUS 129k", "CACHE 140k") plus whether the local cache file
// looks like a pre-fix low-bitrate (<=96k) download worth re-downloading.
func (e *DefaultEngine) GetAudioQuality() (label string, lowCache bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.currentTrack == nil {
		return "", false
	}
	codec := strings.ToUpper(e.currentACodec)
	if codec == "" || codec == "NA" || codec == "NONE" {
		codec = ""
	}
	// Normalise yt-dlp names to what the Sony app cares about.
	switch codec {
	case "MP4A", "M4A", "AAC":
		codec = "AAC"
	case "OPUS":
		codec = "OPUS"
	case "CACHE":
		codec = "CACHE"
	}
	if e.currentABR > 0 {
		if codec == "" {
			return fmt.Sprintf("%.0fk", e.currentABR), e.currentLowCache
		}
		return fmt.Sprintf("%s %.0fk", codec, e.currentABR), e.currentLowCache
	}
	if codec != "" {
		return codec, e.currentLowCache
	}
	return "", e.currentLowCache
}

// GetState returns the current playback state of the player.
func (e *DefaultEngine) GetState() player.State {
	return e.player.State()
}

// UpdateMPRIS syncs the MPRIS position with the player's current position.
func (e *DefaultEngine) UpdateMPRISPosition() {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.mpris != nil {
		e.mpris.UpdatePosition(e.player.Position())
	}
}

// GetPlayPosition returns the current playback position of the active track.
func (e *DefaultEngine) GetPlayPosition() time.Duration {
	return e.player.Position()
}
