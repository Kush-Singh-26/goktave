package db

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
	bolt "go.etcd.io/bbolt"
)

// AddToHistory saves the track and records it in the play history.
func (db *DB) AddToHistory(track provider.Track) error {
	if err := db.SaveTrack(track); err != nil {
		return fmt.Errorf("save track before history: %w", err)
	}
	return db.conn.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketHistory)
		key := []byte(time.Now().Format(time.RFC3339Nano))
		return b.Put(key, []byte(track.VideoID))
	})
}

// AddSearch records a search query in the search history.
func (db *DB) AddSearch(query string) error {
	if query == "" {
		return nil
	}
	return db.conn.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketSearch)
		// Use timestamp as key for ordering, query as value
		key := []byte(time.Now().Format(time.RFC3339Nano))
		if err := b.Put(key, []byte(query)); err != nil {
			return err
		}
		// Evict oldest entries if bucket exceeds 500.
		c := b.Cursor()
		count := 0
		for k, _ := c.First(); k != nil; k, _ = c.Next() {
			count++
		}
		const maxSearchHistory = 500
		if count > maxSearchHistory {
			c = b.Cursor()
			toDelete := make([][]byte, 0, count-maxSearchHistory)
			for k, _ := c.First(); k != nil && count-len(toDelete) > maxSearchHistory; k, _ = c.Next() {
				toDelete = append(toDelete, k)
			}
			for _, k := range toDelete {
				_ = b.Delete(k)
			}
		}
		return nil
	})
}

// GetSearchHistory returns the most recent unique search queries, up to limit.
func (db *DB) GetSearchHistory(limit int) ([]string, error) {
	var history []string
	seen := make(map[string]bool)
	err := db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketSearch)
		c := b.Cursor()
		for k, v := c.Last(); k != nil && len(history) < limit; k, v = c.Prev() {
			query := string(v)
			if !seen[query] {
				history = append(history, query)
				seen[query] = true
			}
		}
		return nil
	})
	return history, err
}

// GetHistory returns the most recently played tracks, up to the given limit.
func (db *DB) GetHistory(limit int) ([]provider.Track, error) {
	var tracks []provider.Track
	err := db.conn.View(func(tx *bolt.Tx) error {
		historyBucket := tx.Bucket(BucketHistory)
		tracksBucket := tx.Bucket(BucketTracks)

		c := historyBucket.Cursor()
		count := 0
		for k, v := c.Last(); k != nil && count < limit; k, v = c.Prev() {
			trackData := tracksBucket.Get(v)
			if trackData != nil {
				var t provider.Track
				if err := json.Unmarshal(trackData, &t); err == nil {
					tracks = append(tracks, t)
					count++
				}
			}
		}
		return nil
	})
	return tracks, err
}
