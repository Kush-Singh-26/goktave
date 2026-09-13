package engine

// SetVolume sets the playback volume (0.0 to 2.0).
func (e *DefaultEngine) SetVolume(v float64) {
	e.player.SetVolume(v)
}

// GetVolume returns the current playback volume.
func (e *DefaultEngine) GetVolume() float64 {
	return e.player.GetVolume()
}
