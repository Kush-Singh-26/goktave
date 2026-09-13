package db

import (
	"testing"
)

func TestSaveLoadState(t *testing.T) {
	database := newTestDB(t)

	type testState struct {
		Position  int    `json:"position"`
		VideoID   string `json:"video_id"`
		Volume    float64 `json:"volume"`
	}

	original := testState{Position: 42, VideoID: "abc", Volume: 0.75}
	if err := database.SaveState("playback", original); err != nil {
		t.Fatal(err)
	}

	var loaded testState
	if err := database.GetState("playback", &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Position != 42 {
		t.Fatalf("Position = %d, want 42", loaded.Position)
	}
	if loaded.VideoID != "abc" {
		t.Fatalf("VideoID = %q, want %q", loaded.VideoID, "abc")
	}
	if loaded.Volume != 0.75 {
		t.Fatalf("Volume = %f, want 0.75", loaded.Volume)
	}
}

func TestGetStateNotFound(t *testing.T) {
	database := newTestDB(t)

	var v any
	err := database.GetState("nonexistent", &v)
	if err == nil {
		t.Fatal("expected error for missing state")
	}
}

func TestSaveStateOverwrites(t *testing.T) {
	database := newTestDB(t)

	database.SaveState("key", map[string]int{"n": 1})
	database.SaveState("key", map[string]int{"n": 2})

	var v map[string]int
	if err := database.GetState("key", &v); err != nil {
		t.Fatal(err)
	}
	if v["n"] != 2 {
		t.Fatalf("n = %d, want 2", v["n"])
	}
}
