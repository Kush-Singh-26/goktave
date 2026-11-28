package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func (e *DefaultEngine) saveQueue() {
	// Assumes lock is held or not needed
	data, err := json.Marshal(e.queue)
	if err != nil {
		logger.L.Error("failed to marshal queue", "err", err)
		return
	}
	// Atomic write: a crash mid-write must not corrupt the persisted queue.
	tmp := e.cfg.QueuePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		logger.L.Error("failed to save queue", "err", err)
		return
	}
	if err := os.Rename(tmp, e.cfg.QueuePath); err != nil {
		logger.L.Error("failed to finalize queue file", "err", err)
	}
}

func (e *DefaultEngine) loadQueue() {
	data, err := os.ReadFile(e.cfg.QueuePath)
	if err != nil {
		if !os.IsNotExist(err) {
			logger.L.Error("failed to read queue file", "err", err)
		}
		return
	}
	var q []provider.Track
	if err := json.Unmarshal(data, &q); err != nil {
		logger.L.Error("failed to unmarshal queue", "err", err)
		return
	}
	e.queue = q
}

// Queue appends the given track to the end of the playback queue.
func (e *DefaultEngine) Queue(track provider.Track) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.queueLocked(track)
}

func (e *DefaultEngine) queueLocked(track provider.Track) {
	logger.L.Info("Adding to queue", "title", track.Title)
	e.queue = append(e.queue, track)
	e.saveQueue()
}

// Next skips to the next track in the queue, fetching radio if empty.
func (e *DefaultEngine) Next() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.nextLocked(db.PlaybackEndManualSkip)
}

func (e *DefaultEngine) nextWithEndReason(endReason string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.nextLocked(endReason)
}

// SetStopAfterCurrent makes playback stop instead of advancing to the next
// track once the current one finishes naturally.
func (e *DefaultEngine) SetStopAfterCurrent(stop bool) {
	e.mu.Lock()
	e.stopAfterCurrent = stop
	e.mu.Unlock()
}

// StopAfterCurrent reports whether the stop-after-current flag is set.
func (e *DefaultEngine) StopAfterCurrent() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.stopAfterCurrent
}

func (e *DefaultEngine) nextLocked(endReason string) error {
	if e.stopAfterCurrent && endReason == db.PlaybackEndCompleted {
		e.stopAfterCurrent = false
		e.finishCurrentPlaybackLocked(endReason, true)
		e.player.Stop()
		e.statusMsg = "Stopped after current track"
		e.statusIsError = false
		return nil
	}

	if len(e.queue) == 0 {
		track := e.currentTrack
		if track != nil {
			// Check circuit breaker before calling provider
			if e.isCircuitOpen() {
				logger.L.Info("Provider circuit breaker is open, skipping recommendation fetch")
				if e.enqueueDownloadedTracksLocked() {
					return e.nextLocked(endReason)
				}
				e.statusMsg = "Provider temporarily unavailable (circuit breaker)"
				e.statusIsError = true
				return nil
			}

			logger.L.Info("Queue empty, fetching radio for", "title", track.Title)
			seed := *track

			var results []provider.Track
			var err error
			for attempt := range e.cfg.RetryAttempts {
				e.mu.Unlock()
				results, err = e.recommender.NextTracks(context.Background(), seed, nil, 20)
				e.mu.Lock()

				if err == nil || !isRetryableError(err) || attempt == e.cfg.RetryAttempts-1 {
					break
				}
				delay := time.Duration(1<<attempt) * time.Second
				logger.L.Warn("Retrying recommendation fetch", "attempt", attempt+1, "delay", delay, "err", err)
				timer := time.NewTimer(delay)
				e.mu.Unlock()
				<-timer.C
				e.mu.Lock()
			}

			if err != nil {
				e.recordProviderFailure()
				logger.L.Error("Failed to fetch recommendations", "err", err)
				if e.enqueueDownloadedTracksLocked() {
					return e.nextLocked(endReason)
				}
				e.statusMsg = fmt.Sprintf("Could not fetch recommendations for %s", track.Title)
				e.statusIsError = true
				return nil
			}

			e.recordProviderSuccess()

			if len(results) == 0 {
				if e.enqueueDownloadedTracksLocked() {
					return e.nextLocked(endReason)
				}
				e.statusMsg = "No recommendations available"
				e.statusIsError = true
				return nil
			}
			if e.currentTrack != nil && e.currentTrack.VideoID == seed.VideoID {
				e.queue = append(e.queue, results...)
				e.saveQueue()
				return e.nextLocked(endReason)
			}
		}
		return nil
	}

	next := e.queue[0]
	e.queue = e.queue[1:]
	e.saveQueue()

	return e.playLockedAfterEnd(next, true, endReason)
}

// enqueueDownloadedTracksLocked adds playable local tracks when online
// recommendations are unavailable. The engine lock must be held by the caller.
func (e *DefaultEngine) enqueueDownloadedTracksLocked() bool {
	tracks, err := e.db.GetDownloadedTracks()
	if err != nil {
		logger.L.Warn("failed to load downloaded tracks for offline playback", "err", err)
		return false
	}

	queued := make(map[string]struct{}, len(e.queue))
	for _, track := range e.queue {
		queued[track.VideoID] = struct{}{}
	}
	for _, track := range tracks {
		if e.currentTrack != nil && track.VideoID == e.currentTrack.VideoID {
			continue
		}
		if _, exists := queued[track.VideoID]; exists {
			continue
		}
		e.queue = append(e.queue, track)
		queued[track.VideoID] = struct{}{}
	}
	if len(e.queue) == 0 {
		return false
	}
	e.saveQueue()
	e.statusMsg = "Continuing with downloaded tracks"
	e.statusIsError = false
	return true
}

func isRetryableError(err error) bool {
	return errors.Is(err, provider.ErrRateLimited)
}

// isCircuitOpen returns true if the provider circuit breaker is tripped.
func (e *DefaultEngine) isCircuitOpen() bool {
	return e.consecutiveProviderFails >= e.cfg.CircuitBreakerThreshold && time.Now().Before(e.circuitOpenUntil)
}

// recordProviderSuccess resets the circuit breaker on a successful provider call.
func (e *DefaultEngine) recordProviderSuccess() {
	e.consecutiveProviderFails = 0
}

// recordProviderFailure increments the failure count and opens the circuit
// if the threshold is exceeded.
func (e *DefaultEngine) recordProviderFailure() {
	e.consecutiveProviderFails++
	if e.consecutiveProviderFails >= e.cfg.CircuitBreakerThreshold {
		e.circuitOpenUntil = time.Now().Add(e.cfg.CircuitBreakerWindow)
		logger.L.Warn("provider circuit breaker opened",
			"consecutive_fails", e.consecutiveProviderFails,
			"retry_after", e.circuitOpenUntil)
	}
}

// GetQueue returns a snapshot copy of the current playback queue.
func (e *DefaultEngine) GetQueue() []provider.Track {
	e.mu.RLock()
	defer e.mu.RUnlock()
	// Return a copy: the UI iterates this lock-free while engine
	// goroutines may append/re-slice the underlying slice.
	q := make([]provider.Track, len(e.queue))
	copy(q, e.queue)
	return q
}

// RemoveFromQueue removes the track at the given index from the queue.
func (e *DefaultEngine) RemoveFromQueue(index int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if index < 0 || index >= len(e.queue) {
		return
	}
	e.queue = append(e.queue[:index], e.queue[index+1:]...)
	e.saveQueue()
}

// ClearQueue empties the entire playback queue.
func (e *DefaultEngine) ClearQueue() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.queue = nil
	e.saveQueue()
}

// PlayFromQueue removes the track at the given index and plays it immediately.
func (e *DefaultEngine) PlayFromQueue(index int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if index < 0 || index >= len(e.queue) {
		return nil
	}
	track := e.queue[index]
	e.queue = append(e.queue[:index], e.queue[index+1:]...)
	e.saveQueue()

	return e.playLocked(track, true)
}

// MoveInQueue moves a track from one index to another within the queue.
func (e *DefaultEngine) MoveInQueue(from, to int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if from < 0 || from >= len(e.queue) || to < 0 || to >= len(e.queue) {
		return
	}
	track := e.queue[from]
	e.queue = append(e.queue[:from], e.queue[from+1:]...)

	newQueue := make([]provider.Track, 0, len(e.queue)+1)
	newQueue = append(newQueue, e.queue[:to]...)
	newQueue = append(newQueue, track)
	newQueue = append(newQueue, e.queue[to:]...)
	e.queue = newQueue
	e.saveQueue()
}

// Shuffle randomly reorders all tracks in the queue.
func (e *DefaultEngine) Shuffle() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if len(e.queue) <= 1 {
		return
	}

	rand.Shuffle(len(e.queue), func(i, j int) {
		e.queue[i], e.queue[j] = e.queue[j], e.queue[i]
	})
	e.saveQueue()
}

// SmartShuffle reorders the queue to maximise artist diversity while keeping
// some proximity to the original order.
func (e *DefaultEngine) SmartShuffle() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if len(e.queue) <= 2 {
		return
	}

	e.queue = smartShuffleTracks(e.queue)
	e.saveQueue()
}

func smartShuffleTracks(tracks []provider.Track) []provider.Track {
	if len(tracks) <= 1 {
		return tracks
	}

	// Group tracks by artist
	artistTracks := make(map[string][]provider.Track)
	var noArtist []provider.Track
	for _, t := range tracks {
		if t.Artist == "" {
			noArtist = append(noArtist, t)
		} else {
			artistTracks[t.Artist] = append(artistTracks[t.Artist], t)
		}
	}

	// Build a round-robin iterator through artists
	type artistQueue struct {
		artist string
		tracks []provider.Track
		pos    int
	}
	var queues []artistQueue
	for artist, trks := range artistTracks {
		queues = append(queues, artistQueue{artist: artist, tracks: trks})
	}
	// Shuffle artist order for randomness
	rand.Shuffle(len(queues), func(i, j int) { queues[i], queues[j] = queues[j], queues[i] })

	result := make([]provider.Track, 0, len(tracks))
	emptyCount := 0

	for len(result) < len(tracks) {
		progress := false
		for i := range queues {
			if queues[i].pos < len(queues[i].tracks) {
				result = append(result, queues[i].tracks[queues[i].pos])
				queues[i].pos++
				progress = true
			}
		}
		// Interleave no-artist tracks periodically
		if emptyCount < len(noArtist) && (len(result)%3 == 0 || !progress) {
			result = append(result, noArtist[emptyCount])
			emptyCount++
			progress = true
		}
		if !progress {
			break
		}
	}

	// Append any remaining no-artist tracks
	for emptyCount < len(noArtist) {
		result = append(result, noArtist[emptyCount])
		emptyCount++
	}

	return result
}
