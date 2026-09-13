package db

import (
	"path/filepath"
	"testing"
)

func TestAddPlaybackEventUpdatesTrackStats(t *testing.T) {
	database := newPlaybackEventTestDB(t)

	if err := database.AddPlaybackEvent(PlaybackEvent{
		ID:              "first",
		VideoID:         "track",
		EndedAt:         100,
		PlayedSeconds:   180,
		DurationSeconds: 200,
		CompletionRatio: 0.9,
		EndReason:       PlaybackEndCompleted,
	}); err != nil {
		t.Fatal(err)
	}
	if err := database.AddPlaybackEvent(PlaybackEvent{
		ID:              "second",
		VideoID:         "track",
		EndedAt:         200,
		PlayedSeconds:   20,
		DurationSeconds: 200,
		CompletionRatio: 0.1,
		EndReason:       PlaybackEndManualSkip,
	}); err != nil {
		t.Fatal(err)
	}

	stats, err := database.GetTrackStats("track")
	if err != nil {
		t.Fatal(err)
	}
	if stats.PlayCount != 2 {
		t.Fatalf("PlayCount = %d, want 2", stats.PlayCount)
	}
	if stats.CompletionCount != 1 {
		t.Fatalf("CompletionCount = %d, want 1", stats.CompletionCount)
	}
	if stats.SkipCount != 1 {
		t.Fatalf("SkipCount = %d, want 1", stats.SkipCount)
	}
	if stats.LastPlayedAt != 200 {
		t.Fatalf("LastPlayedAt = %d, want 200", stats.LastPlayedAt)
	}
	if stats.LastSkippedAt != 200 {
		t.Fatalf("LastSkippedAt = %d, want 200", stats.LastSkippedAt)
	}
	if stats.TotalPlayedSecs != 200 {
		t.Fatalf("TotalPlayedSecs = %d, want 200", stats.TotalPlayedSecs)
	}
	if stats.AvgCompletion != 0.5 {
		t.Fatalf("AvgCompletion = %v, want 0.5", stats.AvgCompletion)
	}
}

func TestGetPlaybackEventsReturnsNewestFirst(t *testing.T) {
	database := newPlaybackEventTestDB(t)

	for _, event := range []PlaybackEvent{
		{ID: "100_track", VideoID: "track-1", EndedAt: 100},
		{ID: "200_track", VideoID: "track-2", EndedAt: 200},
	} {
		if err := database.AddPlaybackEvent(event); err != nil {
			t.Fatal(err)
		}
	}

	events, err := database.GetPlaybackEvents(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].VideoID != "track-2" || events[1].VideoID != "track-1" {
		t.Fatalf("events = %#v, want newest first", events)
	}
}

func newPlaybackEventTestDB(t *testing.T) *DB {
	t.Helper()
	database, err := New(filepath.Join(t.TempDir(), "goktave.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	return database
}
