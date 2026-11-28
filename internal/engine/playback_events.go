package engine

import (
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/logger"
)

func (e *DefaultEngine) finishCurrentPlaybackLocked(endReason string, addToHistory bool) {
	if e.currentTrack == nil || e.currentTrackDone {
		return
	}

	track := *e.currentTrack
	now := time.Now()
	playedSeconds := int(now.Sub(e.currentTrackStart).Seconds())
	if playedSeconds < 0 {
		playedSeconds = 0
	}

	completionRatio := 0.0
	if track.Duration > 0 {
		completionRatio = min(float64(playedSeconds)/float64(track.Duration), 1)
	}

	if addToHistory {
		e.addCurrentTrackToHistoryLocked()
	}

	if err := e.db.AddPlaybackEvent(db.PlaybackEvent{
		VideoID:         track.VideoID,
		StartedAt:       e.currentTrackStart.Unix(),
		EndedAt:         now.Unix(),
		PlayedSeconds:   playedSeconds,
		DurationSeconds: track.Duration,
		CompletionRatio: completionRatio,
		EndReason:       endReason,
	}); err != nil {
		logger.L.Warn("failed to record playback event", "err", err)
	}
	e.currentTrackDone = true
	// A stop (quit, sleep timer) is not the listener moving on: keep the
	// position so the next launch can continue the track.
	if endReason != db.PlaybackEndStop {
		e.clearResumePosition(track.VideoID)
	}
	// Nothing was actually heard when the track failed to start.
	if endReason != db.PlaybackEndPlaybackError {
		e.scrobble(track, e.currentTrackStart, playedSeconds, completionRatio)
	}
}

func (e *DefaultEngine) addCurrentTrackToHistoryLocked() {
	if e.currentTrack == nil {
		return
	}
	if err := e.db.AddToHistory(*e.currentTrack); err != nil {
		logger.L.Warn("failed to add track to history", "err", err)
	}
}
