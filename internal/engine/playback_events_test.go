package engine

import (
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestFinishCurrentPlaybackRecordsEventStatsAndHistory(t *testing.T) {
	database := newTestDB(t)
	engine := New(newTestConfig(t), &fakeRecommendationProvider{}, nil, nil, database)
	engine.currentTrack = &provider.Track{
		VideoID:  "track",
		Title:    "Track",
		Duration: 100,
	}
	engine.currentTrackStart = time.Now().Add(-75 * time.Second)

	engine.finishCurrentPlaybackLocked(db.PlaybackEndCompleted, true)
	engine.finishCurrentPlaybackLocked(db.PlaybackEndCompleted, true)

	stats, err := database.GetTrackStats("track")
	if err != nil {
		t.Fatal(err)
	}
	if stats.PlayCount != 1 {
		t.Fatalf("PlayCount = %d, want 1", stats.PlayCount)
	}
	if stats.CompletionCount != 1 {
		t.Fatalf("CompletionCount = %d, want 1", stats.CompletionCount)
	}
	if stats.AvgCompletion < 0.74 || stats.AvgCompletion > 0.76 {
		t.Fatalf("AvgCompletion = %v, want about 0.75", stats.AvgCompletion)
	}

	history, err := database.GetHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].VideoID != "track" {
		t.Fatalf("history = %#v, want one finished track", history)
	}
}
