package db

import (
	"encoding/json"
	"sort"
	"time"

	bolt "go.etcd.io/bbolt"
)

// ArtistStats holds aggregated listening stats for an artist.
type ArtistStats struct {
	Artist       string `json:"artist"`
	TotalPlays   int    `json:"total_plays"`
	LikedTracks  int    `json:"liked_tracks"`
	TotalTracks  int    `json:"total_tracks"`
	LastPlayedAt int64  `json:"last_played_at"`
}

// GetArtistStats returns the stats for the given artist.
func (db *DB) GetArtistStats(artist string) (*ArtistStats, error) {
	var stats ArtistStats
	err := db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketArtistStats)
		v := b.Get([]byte(artist))
		if v == nil {
			stats = ArtistStats{Artist: artist}
			return nil
		}
		return json.Unmarshal(v, &stats)
	})
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

// UpdateArtistStats increments play count and updates last played time for the
// given artist. If liked is true the liked tracks counter is also incremented.
func (db *DB) UpdateArtistStats(artist string, played bool, liked bool) error {
	if artist == "" {
		return nil
	}
	return db.conn.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketArtistStats)

		var stats ArtistStats
		v := b.Get([]byte(artist))
		if v != nil {
			if err := json.Unmarshal(v, &stats); err != nil {
				return err
			}
		} else {
			stats.Artist = artist
		}

		if played {
			stats.TotalPlays++
			stats.LastPlayedAt = unixNow()
		}
		if liked {
			stats.LikedTracks++
		}

		data, err := json.Marshal(stats)
		if err != nil {
			return err
		}
		return b.Put([]byte(artist), data)
	})
}

// GetTopArtists returns the most-played artists, up to the given limit.
func (db *DB) GetTopArtists(limit int) ([]ArtistStats, error) {
	var all []ArtistStats
	err := db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketArtistStats)
		return b.ForEach(func(k, v []byte) error {
			var s ArtistStats
			if err := json.Unmarshal(v, &s); err == nil {
				all = append(all, s)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].TotalPlays > all[j].TotalPlays
	})
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

func unixNow() int64 {
	return time.Now().Unix()
}
