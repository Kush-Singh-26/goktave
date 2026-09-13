package engine

// GetLyrics returns the lyrics text for the currently playing track.
func (e *DefaultEngine) GetLyrics() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.currentLyrics == "" {
		return "No lyrics available for this track."
	}
	return e.currentLyrics
}
