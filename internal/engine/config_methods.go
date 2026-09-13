package engine

import (
	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
)

// GetConfig returns the current application configuration.
func (e *DefaultEngine) GetConfig() *config.Config {
	return e.cfg
}

// SaveConfig persists the current configuration to the database.
func (e *DefaultEngine) SaveConfig() error {
	return e.db.SaveConfig(e.cfg)
}

// SetRecommendationMode switches the scoring profile used by the recommender
// at runtime. Valid modes are "balanced", "familiar", and "discover".
func (e *DefaultEngine) SetRecommendationMode(mode string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.cfg.RecommendationMode = mode
	switch mode {
	case "familiar":
		e.recommender = newProviderRecommender(e.db, e.provider, config.FamiliarScoringWeights())
	case "discover":
		e.recommender = newProviderRecommender(e.db, e.provider, config.DiscoverScoringWeights())
	default:
		e.cfg.RecommendationMode = "balanced"
		e.recommender = newProviderRecommender(e.db, e.provider, config.DefaultScoringWeights())
	}
}

// GetRecommendationReason returns the scoring reason for the given track from
// the most recent recommendation cycle, or an empty string if unavailable.
func (e *DefaultEngine) GetRecommendationReason(videoID string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if pr, ok := e.recommender.(*providerRecommender); ok {
		reasons := pr.GetLastScoreReasons()
		return reasons[videoID]
	}
	return ""
}

// GetTrackStats returns the playback statistics for the given track.
func (e *DefaultEngine) GetTrackStats(videoID string) (*db.TrackStats, error) {
	return e.db.GetTrackStats(videoID)
}
