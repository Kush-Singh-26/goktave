package engine

import (
	"time"

	"github.com/Kush-Singh-26/goktave/internal/logger"
)

const stateResumePosition = "resume_position"

type resumePosition struct {
	VideoID string `json:"video_id"`
	Seconds int    `json:"seconds"`
}

// SaveResumePosition records how far into the current track playback has got
// so the next launch can continue where the previous one stopped.
func (e *DefaultEngine) SaveResumePosition(pos time.Duration) {
	e.mu.RLock()
	track := e.currentTrack
	e.mu.RUnlock()
	if track == nil || pos <= 0 {
		return
	}
	// Restarting this close to the end is worse than starting over.
	if track.Duration > 0 && int(pos.Seconds()) >= track.Duration-5 {
		e.clearResumePosition(track.VideoID)
		return
	}
	if err := e.db.SaveState(stateResumePosition, resumePosition{
		VideoID: track.VideoID,
		Seconds: int(pos.Seconds()),
	}); err != nil {
		logger.L.Warn("failed to save resume position", "err", err)
	}
}

// ResumePosition returns the saved position for the given track, or 0.
func (e *DefaultEngine) ResumePosition(videoID string) time.Duration {
	var r resumePosition
	if err := e.db.GetState(stateResumePosition, &r); err != nil || r.VideoID != videoID {
		return 0
	}
	return time.Duration(r.Seconds) * time.Second
}

// clearResumePosition drops a saved position for a track that finished.
func (e *DefaultEngine) clearResumePosition(videoID string) {
	var r resumePosition
	if err := e.db.GetState(stateResumePosition, &r); err != nil || r.VideoID != videoID {
		return
	}
	_ = e.db.SaveState(stateResumePosition, resumePosition{VideoID: videoID})
}
