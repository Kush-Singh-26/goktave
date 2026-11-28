package engine

import (
	"context"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

const (
	stateAvoidArtists = "rec_avoid_artists"
	stateTrackBias    = "rec_track_bias"

	// biasStep is how far one More/Less like click moves a track score.
	biasStep = 50
)

// SetTrackBias nudges a track up or down in future radio queues.
func (e *DefaultEngine) SetTrackBias(videoID string, delta int) {
	if videoID == "" {
		return
	}
	bias := e.trackBiases()
	bias[videoID] = min(max(bias[videoID]+delta, -4*biasStep), 4*biasStep)
	if err := e.db.SaveState(stateTrackBias, bias); err != nil {
		logger.L.Warn("failed to save track bias", "err", err)
	}
}

// TrackBias returns the saved bias for a track, which is negative when the
// listener asked to hear it less.
func (e *DefaultEngine) TrackBias(videoID string) int {
	return e.trackBiases()[videoID]
}

// AvoidArtist keeps the artist out of future radio queues.
func (e *DefaultEngine) AvoidArtist(artist string) {
	if artist == "" {
		return
	}
	artists := e.avoidedArtists()
	if artists[artist] {
		return
	}
	artists[artist] = true
	if err := e.db.SaveState(stateAvoidArtists, artists); err != nil {
		logger.L.Warn("failed to save avoided artist", "err", err)
	}
}

// AllowArtist undoes AvoidArtist.
func (e *DefaultEngine) AllowArtist(artist string) {
	artists := e.avoidedArtists()
	if !artists[artist] {
		return
	}
	delete(artists, artist)
	if err := e.db.SaveState(stateAvoidArtists, artists); err != nil {
		logger.L.Warn("failed to save avoided artists", "err", err)
	}
}

// IsArtistAvoided reports whether the artist is excluded from radio.
func (e *DefaultEngine) IsArtistAvoided(artist string) bool {
	return e.avoidedArtists()[artist]
}

// StartRadio restarts the queue from the given track's radio. When the track
// is already playing the audio continues; only the queue is rebuilt.
func (e *DefaultEngine) StartRadio(track provider.Track) error {
	e.mu.RLock()
	sameTrack := e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID
	e.mu.RUnlock()

	e.mu.Lock()
	e.queue = nil
	e.saveQueue()
	e.mu.Unlock()

	if sameTrack {
		go e.fillRadio(track)
		return nil
	}
	return e.Play(track)
}

func (e *DefaultEngine) fillRadio(track provider.Track) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tracks, _, err := e.provider.GetUpNext(ctx, track.VideoID)
	if err != nil {
		logger.L.Warn("start radio failed", "err", err)
		e.setStatus("Could not start radio", true)
		return
	}
	ranked := e.recommender.RankCandidates(track, tracks, nil, 20)
	if len(ranked) == 0 {
		e.setStatus("No radio tracks available", true)
		return
	}

	e.mu.Lock()
	// Drop the result if the listener moved on while it was loading.
	if e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID && len(e.queue) == 0 {
		e.queue = append(e.queue, ranked...)
		e.saveQueue()
	}
	e.mu.Unlock()
}

func (e *DefaultEngine) trackBiases() map[string]int {
	bias := make(map[string]int)
	_ = e.db.GetState(stateTrackBias, &bias)
	return bias
}

func (e *DefaultEngine) avoidedArtists() map[string]bool {
	artists := make(map[string]bool)
	_ = e.db.GetState(stateAvoidArtists, &artists)
	return artists
}
