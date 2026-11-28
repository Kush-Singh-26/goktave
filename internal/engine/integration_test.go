package engine

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestManualQueueOrderRespected(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{waitRelease: make(chan struct{})}
	engine := newTestEngine(t, prov, ext, pl, database)
	t.Cleanup(func() {
		engine.Stop()
		close(pl.waitRelease)
	})

	engine.Queue(provider.Track{VideoID: "v1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "v2", Title: "Track 2"})
	engine.Queue(provider.Track{VideoID: "v3", Title: "Track 3"})

	engine.Play(provider.Track{VideoID: "start", Title: "Start"})

	// Play first queued track
	engine.Next()
	if current := engine.GetCurrentTrack(); current.VideoID != "v1" {
		t.Fatalf("after first Next, got %q, want v1", current.VideoID)
	}

	// Play second queued track
	engine.Next()
	if current := engine.GetCurrentTrack(); current.VideoID != "v2" {
		t.Fatalf("after second Next, got %q, want v2", current.VideoID)
	}

	// Play third queued track
	engine.Next()
	if current := engine.GetCurrentTrack(); current.VideoID != "v3" {
		t.Fatalf("after third Next, got %q, want v3", current.VideoID)
	}
}

func TestEmptyQueueAutoFillsFromRecommender(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{
		tracks: []provider.Track{
			{VideoID: "seed", Title: "Seed"},
			{VideoID: "rec1", Title: "Rec 1"},
			{VideoID: "rec2", Title: "Rec 2"},
		},
	}
	ext := &fakeExtractor{}
	pl := &fakePlayer{waitRelease: make(chan struct{})}
	engine := newTestEngine(t, prov, ext, pl, database)
	t.Cleanup(func() {
		engine.Stop()
		close(pl.waitRelease)
	})

	// Play a track with empty queue — Next should trigger recommender
	engine.Play(provider.Track{VideoID: "seed", Title: "Seed"})

	engine.Next()

	// Queue should have been filled with recommendations
	queue := engine.GetQueue()
	if len(queue) == 0 {
		t.Fatal("expected queue to be auto-filled from recommender")
	}

	// Current track should be one of the recommendations
	current := engine.GetCurrentTrack()
	if current == nil {
		t.Fatal("current track should not be nil after auto-fill")
	}
}
