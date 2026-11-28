package engine

import (
	"context"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
	"github.com/Kush-Singh-26/goktave/internal/scrobble"
)

// scrobbleThresholds follow the usual "half the track or four minutes" rule.
const scrobbleSeconds = 240

// scrobble reports a finished listen to ListenBrainz when the listener played
// enough of it. The HTTP call runs in the background so playback never waits.
func (e *DefaultEngine) scrobble(track provider.Track, started time.Time, playedSeconds int, completionRatio float64) {
	if !e.cfg.ListenBrainzEnabled || e.cfg.ListenBrainzToken == "" {
		return
	}
	if playedSeconds < scrobbleSeconds && completionRatio < 0.5 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		client := &scrobble.ListenBrainz{Token: e.cfg.ListenBrainzToken}
		if err := client.Submit(ctx, track, started); err != nil {
			logger.L.Warn("listenbrainz scrobble failed", "title", track.Title, "err", err)
		}
	}()
}
