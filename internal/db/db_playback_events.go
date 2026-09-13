package db

import (
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"
)

// PlaybackEnd* constants describe why a playback session ended.
const (
	PlaybackEndCompleted     = "completed"
	PlaybackEndManualSkip    = "manual_skip"
	PlaybackEndPrevious      = "previous"
	PlaybackEndStop          = "stop"
	PlaybackEndPlaybackError = "playback_error"
	PlaybackEndSeekRestart   = "seek_restart"
)

// PlaybackEvent records a single playback session for analytics.
type PlaybackEvent struct {
	ID              string  `json:"id"`
	VideoID         string  `json:"video_id"`
	StartedAt       int64   `json:"started_at"`
	EndedAt         int64   `json:"ended_at"`
	PlayedSeconds   int     `json:"played_seconds"`
	DurationSeconds int     `json:"duration_seconds"`
	CompletionRatio float64 `json:"completion_ratio"`
	Source          string  `json:"source"`
	EndReason       string  `json:"end_reason"`
}

// TrackStats aggregates playback statistics for a single track.
type TrackStats struct {
	VideoID         string  `json:"video_id"`
	PlayCount       int     `json:"play_count"`
	CompletionCount int     `json:"completion_count"`
	SkipCount       int     `json:"skip_count"`
	LastPlayedAt    int64   `json:"last_played_at"`
	LastSkippedAt   int64   `json:"last_skipped_at"`
	TotalPlayedSecs int     `json:"total_played_secs"`
	AvgCompletion   float64 `json:"avg_completion"`
}

// AddPlaybackEvent records a playback event and updates the track's aggregated stats.
func (db *DB) AddPlaybackEvent(event PlaybackEvent) error {
	if event.VideoID == "" {
		return nil
	}
	if event.EndedAt == 0 {
		event.EndedAt = time.Now().Unix()
	}
	if event.ID == "" {
		event.ID = fmt.Sprintf("%d_%s", time.Now().UnixNano(), event.VideoID)
	}

	return db.conn.Update(func(tx *bolt.Tx) error {
		events := tx.Bucket(BucketPlaybackEvents)
		data, err := json.Marshal(event)
		if err != nil {
			return err
		}
		if err := events.Put([]byte(event.ID), data); err != nil {
			return err
		}

		statsBucket := tx.Bucket(BucketTrackStats)
		stats := TrackStats{VideoID: event.VideoID}
		if current := statsBucket.Get([]byte(event.VideoID)); current != nil {
			if err := json.Unmarshal(current, &stats); err != nil {
				return err
			}
		}

		stats.PlayCount++
		stats.TotalPlayedSecs += event.PlayedSeconds
		stats.LastPlayedAt = event.EndedAt
		stats.AvgCompletion = ((stats.AvgCompletion * float64(stats.PlayCount-1)) + event.CompletionRatio) / float64(stats.PlayCount)

		switch event.EndReason {
		case PlaybackEndCompleted:
			stats.CompletionCount++
		case PlaybackEndManualSkip, PlaybackEndPrevious:
			stats.SkipCount++
			stats.LastSkippedAt = event.EndedAt
		}

		statsData, err := json.Marshal(stats)
		if err != nil {
			return err
		}
		return statsBucket.Put([]byte(event.VideoID), statsData)
	})
}

// GetTrackStats returns the aggregated playback stats for a single track.
func (db *DB) GetTrackStats(videoID string) (*TrackStats, error) {
	var stats TrackStats
	err := db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketTrackStats)
		v := b.Get([]byte(videoID))
		if v == nil {
			return fmt.Errorf("track stats not found")
		}
		return json.Unmarshal(v, &stats)
	})
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

// GetTrackStatsBatch returns aggregated stats for multiple tracks in a single read.
func (db *DB) GetTrackStatsBatch(videoIDs []string) map[string]*TrackStats {
	result := make(map[string]*TrackStats, len(videoIDs))
	_ = db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketTrackStats)
		for _, id := range videoIDs {
			v := b.Get([]byte(id))
			if v == nil {
				continue
			}
			var stats TrackStats
			if err := json.Unmarshal(v, &stats); err == nil {
				result[id] = &stats
			}
		}
		return nil
	})
	return result
}

// GetPlaybackEvents returns the most recent playback events, up to the given limit.
func (db *DB) GetPlaybackEvents(limit int) ([]PlaybackEvent, error) {
	var events []PlaybackEvent
	err := db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketPlaybackEvents)
		c := b.Cursor()
		for k, v := c.Last(); k != nil && len(events) < limit; k, v = c.Prev() {
			var event PlaybackEvent
			if err := json.Unmarshal(v, &event); err == nil {
				events = append(events, event)
			}
		}
		return nil
	})
	return events, err
}
