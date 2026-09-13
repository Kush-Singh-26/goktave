package engine

import "github.com/Kush-Singh-26/goktave/internal/provider"

// ToggleLike flips the like status for the given track and returns the new state.
func (e *DefaultEngine) ToggleLike(videoID string) (bool, error) {
	return e.db.ToggleLike(videoID)
}

// IsLiked reports whether the given track is in the user's likes.
func (e *DefaultEngine) IsLiked(videoID string) bool {
	return e.db.IsLiked(videoID)
}

// GetLikedTracks returns all tracks the user has liked.
func (e *DefaultEngine) GetLikedTracks() ([]provider.Track, error) {
	return e.db.GetLikedTracks()
}
