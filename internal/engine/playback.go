package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

// Play starts playback of the given track, replacing any currently playing track.
func (e *DefaultEngine) Play(track provider.Track) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.playLockedWithOffset(track, true, 0, db.PlaybackEndManualSkip, true)
}

func (e *DefaultEngine) playLocked(track provider.Track, addToHistory bool) error {
	return e.playLockedAfterEnd(track, addToHistory, db.PlaybackEndManualSkip)
}

func (e *DefaultEngine) playLockedAfterEnd(track provider.Track, addToHistory bool, endReason string) error {
	return e.playLockedWithOffset(track, addToHistory, 0, endReason, true)
}

func (e *DefaultEngine) playLockedWithOffset(track provider.Track, addToHistory bool, offset time.Duration, endReason string, finishPrevious bool) error {
	// Try to get enriched metadata from DB
	if dbTrack, err := e.db.GetTrack(track.VideoID); err == nil {
		track = *dbTrack
	}

	logger.L.Info("Engine playing track", "title", track.Title, "id", track.VideoID, "offset", offset)

	e.currentLyrics = "Fetching lyrics..."
	e.lyricsBrowseID = ""

	if e.mpris != nil {
		e.mpris.UpdateMetadata(&track)
		e.mpris.UpdatePosition(offset)
		e.mpris.UpdateStatus("Playing")
	}

	if e.cancel != nil {
		e.cancel()
	}
	e.player.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel

	if finishPrevious {
		e.finishCurrentPlaybackLocked(endReason, addToHistory)
	}

	if e.currentTrack == nil || e.currentTrack.VideoID != track.VideoID {
		e.currentStreamURL = ""
		e.currentACodec = ""
		e.currentABR = 0
		e.currentLowCache = false
	}

	trackCopy := track
	e.currentTrack = &trackCopy
	e.currentTrackStart = time.Now().Add(-offset)
	e.currentTrackDone = false
	e.saveState()

	// Background task for lyrics and suggestions
	go func() {
		logger.L.Debug("Engine fetching UpNext", "videoId", track.VideoID)
		tracks, browseID, err := e.provider.GetUpNext(ctx, track.VideoID)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.L.Error("Engine UpNext failed", "err", err)
			return
		}

		logger.L.Debug("Engine UpNext success", "tracksCount", len(tracks), "browseID", browseID)

		e.mu.Lock()
		if ctx.Err() != nil {
			e.mu.Unlock()
			return
		}
		e.lyricsBrowseID = browseID

		// Refresh current track metadata if thumbnails are missing (e.g. from old DB/Queue)
		if e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID && e.currentTrack.ThumbURL == "" && len(tracks) > 0 {
			if tracks[0].VideoID == track.VideoID {
				e.currentTrack.ThumbURL = tracks[0].ThumbURL
			}
		}

		// Only fill the queue if this track is still the current one —
		// a slow response after rapid skipping must not populate the
		// queue with radio tracks for the previous song.
		if len(e.queue) == 0 && len(tracks) > 1 &&
			e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID {
			recommended := e.recommender.RankCandidates(track, tracks, e.queue, 20)
			if len(recommended) > 0 {
				e.queue = append(e.queue, recommended...)
				e.saveQueue()
			}
		}
		e.mu.Unlock()

		// Check local disk cache first
		localLrcPath := filepath.Join(e.cfg.AudioCacheDir, track.VideoID+".lrc")
		if data, err := os.ReadFile(localLrcPath); err == nil && len(data) > 0 {
			logger.L.Info("Loaded lyrics from local cache", "title", track.Title)
			e.setLyrics(track, string(data))
			return
		}

		// Fetch lyrics: try LrcLib first for premium synced/plain lyrics, fall back to YouTube Music
		logger.L.Debug("Engine fetching lyrics from LrcLib...")
		lrcLyrics, err := e.fetchLrcLibLyrics(ctx, track.Title, track.Artist, track.Duration)
		if err == nil && lrcLyrics != "" {
			e.setLyrics(track, lrcLyrics)
			e.cacheLyricsFile(track.VideoID, lrcLyrics)
		} else {
			logger.L.Debug("LrcLib lyrics fetch failed, trying YTM fallback", "err", err)
			if browseID != "" {
				logger.L.Debug("Engine fetching YTM lyrics", "browseID", browseID)
				ytmLyrics, err := e.provider.GetLyrics(ctx, browseID)
				if err == nil && ytmLyrics != "" {
					logger.L.Debug("Engine YTM lyrics success", "len", len(ytmLyrics))
					e.setLyrics(track, ytmLyrics)
				} else {
					logger.L.Error("Engine YTM lyrics failed", "err", err)
					e.setLyrics(track, "Could not fetch lyrics.")
					ytmLyrics = ""
				}
				if ytmLyrics != "" {
					e.cacheLyricsFile(track.VideoID, ytmLyrics)
				}
			} else {
				e.setLyrics(track, "No lyrics available for this track.")
			}
		}
	}()

	go func() {
		var streamURL string
		var aCodec string
		var aBR float64
		lowCache := false

		// 1. Check if local file exists (Highest priority)
		localPath := track.LocalPath
		if localPath == "" {
			localPath = filepath.Join(e.cfg.AudioCacheDir, track.VideoID+".webm")
		}
		if fi, err := os.Stat(localPath); err == nil {
			logger.L.Info("Playing from local cache", "title", track.Title)
			streamURL = localPath
			aCodec = "cache"
			// ponytail: size/duration estimate instead of ffprobe, re-download if low
			if track.Duration > 0 {
				aBR = float64(fi.Size()*8) / 1000 / float64(track.Duration)
				lowCache = aBR > 0 && aBR < 100
			}

			// Update DB with local path and LastPlayed
			track.LocalPath = localPath
			track.LastPlayed = time.Now().Unix()
			_ = e.db.SaveTrack(track)
		}

		// 2. Check if preloaded URL exists
		if streamURL == "" {
			e.mu.Lock()
			if e.preloadID == track.VideoID && e.preloadURL != "" {
				logger.L.Info("Using preloaded URL", "title", track.Title)
				streamURL = e.preloadURL
				aCodec = e.preloadACodec
				aBR = e.preloadABR
				e.preloadID = ""
				e.preloadURL = ""
				e.preloadACodec = ""
				e.preloadABR = 0
			}
			e.mu.Unlock()
		}

		// 3. Check if cached stream URL exists
		if streamURL == "" {
			e.mu.Lock()
			if e.currentStreamURL != "" {
				streamURL = e.currentStreamURL
				aCodec = e.currentACodec
				aBR = e.currentABR
			}
			e.mu.Unlock()
		}

		// 4. Extract fresh URL
		if streamURL == "" {
			info, err := e.extractor.Extract(ctx, track.VideoID)
			if err != nil {
				e.handlePlaybackFailure(track, addToHistory, fmt.Errorf("extract stream: %w", err))
				return
			}
			streamURL = info.URL
			aCodec = info.ACodec
			aBR = info.ABR
		}

		// Trigger background download whenever the track isn't already on
		// disk, regardless of which source provided the stream URL —
		// otherwise tracks played from a preloaded/cached URL are never
		// cached. downloadTrack itself dedupes concurrent and finished
		// downloads.
		e.downloadTrack(track)

		e.mu.Lock()
		e.currentStreamURL = streamURL
		e.currentACodec = aCodec
		e.currentABR = aBR
		e.currentLowCache = lowCache
		e.mu.Unlock()

		if err := e.player.PlayWithOffset(streamURL, offset); err != nil {
			e.handlePlaybackFailure(track, addToHistory, err)
			return
		}

		e.mu.Lock()
		e.retryCount = 0
		e.mu.Unlock()

		err := e.player.Wait()
		e.mu.Lock()
		if ctx.Err() != nil {
			e.mu.Unlock()
			return
		}
		if err == nil && e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID {
			e.mu.Unlock()
			e.nextWithEndReason(db.PlaybackEndCompleted)
		} else if err != nil && e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID {
			e.mu.Unlock()
			// ffmpeg died mid-stream: treat like any other playback failure
			e.handlePlaybackFailure(track, true, err)
		} else {
			e.mu.Unlock()
		}
	}()

	return nil
}

// handlePlaybackFailure logs a failed playback attempt, drops every copy of
// the (likely dead) stream URL so retries resolve a fresh one, surfaces the
// failure to the UI and auto-skips when appropriate.
func (e *DefaultEngine) handlePlaybackFailure(track provider.Track, addToHistory bool, cause error) {
	logger.L.Error("playback failed", "title", track.Title, "err", cause)

	e.extractor.Invalidate(track.VideoID)

	e.mu.Lock()
	if e.currentTrack != nil && e.currentTrack.VideoID == track.VideoID {
		e.finishCurrentPlaybackLocked(db.PlaybackEndPlaybackError, addToHistory)
		e.currentStreamURL = ""
		e.currentACodec = ""
		e.currentABR = 0
		e.currentLowCache = false
	}
	e.preloadID = ""
	e.preloadURL = ""
	e.preloadACodec = ""
	e.preloadABR = 0
	skip := addToHistory && e.retryCount < 3
	giveUp := addToHistory && !skip
	if skip {
		e.retryCount++
	} else {
		e.retryCount = 0
	}
	e.mu.Unlock()

	switch {
	case giveUp:
		e.setStatus(fmt.Sprintf("✗ Playback stopped — couldn't load %s", track.Title), true)
	case skip:
		e.setStatus(fmt.Sprintf("✗ Skipping %s (%v)", track.Title, cause), true)
	default:
		e.setStatus(fmt.Sprintf("✗ Couldn't play %s (%v)", track.Title, cause), true)
	}

	if skip {
		e.nextWithEndReason(db.PlaybackEndPlaybackError)
	}
}

// setLyrics updates the current lyrics only if the given track is still the
// one playing, so a stale async response can't overwrite the new song.
func (e *DefaultEngine) setLyrics(track provider.Track, lyrics string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.currentTrack == nil || e.currentTrack.VideoID != track.VideoID {
		return
	}
	e.currentLyrics = lyrics
}

// Seek jumps to the given offset in the current track, restarting playback.
func (e *DefaultEngine) Seek(offset time.Duration) error {
	e.mu.Lock()
	if e.currentTrack == nil {
		e.mu.Unlock()
		return nil
	}
	track := *e.currentTrack
	e.mu.Unlock()

	if offset < 0 {
		offset = 0
	}
	if track.Duration > 0 {
		max := time.Duration(track.Duration)*time.Second - time.Second
		if max < 0 {
			max = 0
		}
		if offset > max {
			offset = max
		}
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	return e.playLockedWithOffset(track, false, offset, db.PlaybackEndSeekRestart, false)
}

// Stop halts the current playback and resets the player.
func (e *DefaultEngine) Stop() {
	// Keep where the listener was: Stop is how both frontends shut down, and
	// the next launch should continue from here rather than from the start.
	e.SaveResumePosition(e.player.Position())

	e.mu.Lock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.finishCurrentPlaybackLocked(db.PlaybackEndStop, false)
	e.mu.Unlock()

	e.player.Stop()
	if e.mpris != nil {
		e.mpris.UpdatePosition(0)
		e.mpris.UpdateStatus("Stopped")
	}
}

// TogglePause pauses if playing or resumes if paused; returns true if paused.
func (e *DefaultEngine) TogglePause() bool {
	e.mu.Lock()
	if e.player.State() == player.StateStopped && e.currentTrack != nil {
		t := *e.currentTrack
		pos := e.player.LastPosition()
		// A position restored from the previous launch is the only one
		// available after a restart, where the player reports zero.
		if saved := e.ResumePosition(t.VideoID); saved > pos {
			pos = saved
		}
		// Never resume in the last second: that just ends the track again.
		if t.Duration > 0 && pos >= time.Duration(t.Duration)*time.Second-time.Second {
			pos = 0
		}
		err := e.playLockedWithOffset(t, false, pos, db.PlaybackEndSeekRestart, false)
		e.mu.Unlock()
		if err != nil {
			logger.L.Error("failed to resume stopped track", "err", err)
		}
		return false
	}
	e.mu.Unlock()

	paused := e.player.TogglePause()
	if e.mpris != nil {
		pos := e.player.Position()
		if paused {
			// Sync position cache immediately before signalling Paused.
			// Some widgets query Position right after receiving PlaybackStatus=Paused.
			e.mpris.UpdatePosition(pos)
			e.mpris.UpdateStatus("Paused")
		} else {
			// Emit Seeked so widgets reset their local position tracker to the
			// exact resume point instead of extrapolating from a stale value.
			e.mpris.EmitSeeked(pos)
			e.mpris.UpdateStatus("Playing")
		}
	}
	return paused
}
