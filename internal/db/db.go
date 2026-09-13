package db

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

// BucketTracks is the BoltDB bucket for track metadata.
var (
	BucketTracks         = []byte("Tracks")
	BucketLikes          = []byte("Likes")
	BucketHistory        = []byte("History")
	BucketSearch         = []byte("SearchHistory")
	BucketPlaylists      = []byte("Playlists")
	BucketState          = []byte("State")
	BucketPlaybackEvents = []byte("PlaybackEvents")
	BucketTrackStats     = []byte("TrackStats")
	BucketArtistStats    = []byte("ArtistStats")
)

// Playlist represents a named collection of track IDs.
type Playlist struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	TrackIDs  []string `json:"track_ids"`
	CreatedAt int64    `json:"created_at"`
}

// DB wraps a BoltDB connection and provides typed access to application buckets.
type DB struct {
	conn *bolt.DB
}

// New opens or creates a BoltDB database at the given path and ensures all
// required buckets exist.
func New(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	conn, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	err = conn.Update(func(tx *bolt.Tx) error {
		buckets := [][]byte{BucketTracks, BucketLikes, BucketHistory, BucketSearch, BucketPlaylists, BucketState, BucketPlaybackEvents, BucketTrackStats, BucketArtistStats}
		for _, b := range buckets {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &DB{conn: conn}, nil
}

// Close closes the underlying BoltDB connection.
func (db *DB) Close() error {
	return db.conn.Close()
}
