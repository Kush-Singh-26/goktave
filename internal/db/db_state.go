package db

import (
	"encoding/json"
	"fmt"

	bolt "go.etcd.io/bbolt"
)

// SaveConfig persists an arbitrary config value under the "config" key.
func (db *DB) SaveConfig(cfg any) error {
	return db.SaveState("config", cfg)
}

// SaveState persists an arbitrary value under the given key.
func (db *DB) SaveState(key string, value any) error {
	return db.conn.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketState)
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		return b.Put([]byte(key), data)
	})
}

// GetState retrieves a previously saved value by key and unmarshals it into v.
func (db *DB) GetState(key string, v any) error {
	return db.conn.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(BucketState)
		data := b.Get([]byte(key))
		if data == nil {
			return fmt.Errorf("state not found")
		}
		return json.Unmarshal(data, v)
	})
}
