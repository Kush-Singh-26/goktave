package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/extractor"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestQueueAddsTrack(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	queue := engine.GetQueue()
	if len(queue) != 1 {
		t.Fatalf("expected 1 track in queue, got %d", len(queue))
	}
	if queue[0].VideoID != "vid1" {
		t.Fatalf("expected vid1, got %s", queue[0].VideoID)
	}
}

func TestQueueAddsMultipleTracks(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "vid2", Title: "Track 2"})
	engine.Queue(provider.Track{VideoID: "vid3", Title: "Track 3"})

	queue := engine.GetQueue()
	if len(queue) != 3 {
		t.Fatalf("expected 3 tracks in queue, got %d", len(queue))
	}
}

func TestClearQueue(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "vid2", Title: "Track 2"})
	engine.ClearQueue()

	queue := engine.GetQueue()
	if len(queue) != 0 {
		t.Fatalf("expected empty queue, got %d tracks", len(queue))
	}
}

func TestRemoveFromQueue(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "vid2", Title: "Track 2"})
	engine.Queue(provider.Track{VideoID: "vid3", Title: "Track 3"})
	engine.RemoveFromQueue(1)

	queue := engine.GetQueue()
	if len(queue) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(queue))
	}
	if queue[0].VideoID != "vid1" || queue[1].VideoID != "vid3" {
		t.Fatalf("unexpected queue order: %v", queue)
	}
}

func TestMoveInQueue(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "vid2", Title: "Track 2"})
	engine.Queue(provider.Track{VideoID: "vid3", Title: "Track 3"})
	engine.MoveInQueue(2, 0)

	queue := engine.GetQueue()
	if len(queue) != 3 {
		t.Fatalf("expected 3 tracks, got %d", len(queue))
	}
	if queue[0].VideoID != "vid3" || queue[1].VideoID != "vid1" || queue[2].VideoID != "vid2" {
		t.Fatalf("unexpected queue order after move: %v", queue)
	}
}

func TestSmartShuffleArtistSpacing(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	tracks := []provider.Track{
		{VideoID: "a1", Title: "A1", Artist: "Artist A"},
		{VideoID: "a2", Title: "A2", Artist: "Artist A"},
		{VideoID: "b1", Title: "B1", Artist: "Artist B"},
		{VideoID: "b2", Title: "B2", Artist: "Artist B"},
		{VideoID: "c1", Title: "C1", Artist: "Artist C"},
	}
	for _, tr := range tracks {
		engine.Queue(tr)
	}

	engine.SmartShuffle()

	queue := engine.GetQueue()
	if len(queue) != 5 {
		t.Fatalf("expected 5 tracks after smart shuffle, got %d", len(queue))
	}

	// Verify no same-artist back-to-back pairs (with tolerance for randomness)
	sameArtistPairs := 0
	for i := 0; i < len(queue)-1; i++ {
		if queue[i].Artist == queue[i+1].Artist && queue[i].Artist != "" {
			sameArtistPairs++
		}
	}
	// With 5 tracks and 3 artists, we should have at most 1 same-artist pair
	if sameArtistPairs > 1 {
		t.Errorf("too many same-artist back-to-back pairs: %d (want <= 1)", sameArtistPairs)
	}
}

func TestShuffle(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	for i := range 20 {
		engine.Queue(provider.Track{VideoID: "v" + string(rune('0'+i)), Title: "T"})
	}

	original := make([]string, 20)
	for i, tr := range engine.GetQueue() {
		original[i] = tr.VideoID
	}

	engine.Shuffle()

	shuffled := engine.GetQueue()
	if len(shuffled) != 20 {
		t.Fatalf("expected 20 tracks, got %d", len(shuffled))
	}

	sameOrder := true
	for i, tr := range shuffled {
		if tr.VideoID != original[i] {
			sameOrder = false
			break
		}
	}
	if sameOrder {
		t.Fatal("shuffle did not change order")
	}
}

func TestSaveLoadQueue(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")

	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	cfg := newTestConfig(t)
	cfg.QueuePath = queuePath
	engine := New(cfg, prov, ext, pl, database)

	engine.Queue(provider.Track{VideoID: "vid1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "vid2", Title: "Track 2"})

	if _, err := os.Stat(queuePath); os.IsNotExist(err) {
		t.Fatal("expected queue file to be created")
	}

	engine2 := New(cfg, prov, ext, pl, database)
	queue := engine2.GetQueue()
	if len(queue) != 2 {
		t.Fatalf("expected 2 tracks after load, got %d", len(queue))
	}
	if queue[0].VideoID != "vid1" || queue[1].VideoID != "vid2" {
		t.Fatalf("unexpected queue after load: %v", queue)
	}
}

func newTestEngine(t *testing.T, prov provider.Provider, ext extractor.Extractor, pl player.AudioPlayer, database *db.DB) *DefaultEngine {
	t.Helper()
	engine := New(newTestConfig(t), prov, ext, pl, database)
	if fake, ok := pl.(*fakePlayer); ok {
		if fake.waitRelease == nil {
			fake.waitRelease = make(chan struct{})
			t.Cleanup(func() {
				engine.Stop()
				close(fake.waitRelease)
			})
		} else {
			t.Cleanup(engine.Stop)
		}
	}
	return engine
}
