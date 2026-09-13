package engine

import (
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
