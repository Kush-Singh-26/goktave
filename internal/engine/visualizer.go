package engine

// GetVisualizerBars returns n frequency-amplitude bars from the real-time visualizer.
func (e *DefaultEngine) GetVisualizerBars(n int) []float64 {
	return e.player.GetVisualizerBars(n)
}
