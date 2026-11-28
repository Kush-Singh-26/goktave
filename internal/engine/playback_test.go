package engine

import (
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestPlaySetsCurrentTrack(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	track := provider.Track{VideoID: "vid1", Title: "Test Track", Artist: "Artist A"}
	if err := engine.Play(track); err != nil {
		t.Fatal(err)
	}

	current := engine.GetCurrentTrack()
	if current == nil {
		t.Fatal("current track should not be nil after Play")
	}
	if current.VideoID != "vid1" {
		t.Fatalf("VideoID = %q, want %q", current.VideoID, "vid1")
	}
}

func TestPlayReplacesCurrentTrack(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Play(provider.Track{VideoID: "v1", Title: "First"})
	engine.Play(provider.Track{VideoID: "v2", Title: "Second"})

	current := engine.GetCurrentTrack()
	if current.VideoID != "v2" {
		t.Fatalf("VideoID = %q, want %q", current.VideoID, "v2")
	}
}

func TestStop(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Play(provider.Track{VideoID: "v1", Title: "Track"})
	engine.Stop()

	if pl.state != 0 { // StateStopped = 0
		t.Fatalf("player state = %v, want Stopped", pl.state)
	}
}

func TestTogglePause(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Play(provider.Track{VideoID: "v1", Title: "Track"})

	// Play() is async — set player state to Playing to simulate goroutine completion
	pl.state = 1 // StatePlaying

	paused := engine.TogglePause()
	if !paused {
		t.Fatal("first toggle should pause")
	}

	paused = engine.TogglePause()
	if paused {
		t.Fatal("second toggle should resume")
	}
}

func TestSeekClampsNegativeToZero(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Play(provider.Track{VideoID: "v1", Title: "Track", Duration: 200})

	// Seek with negative offset should be clamped to 0 — no panic
	err := engine.Seek(-10)
	if err != nil {
		t.Fatalf("Seek(-10) returned error: %v", err)
	}
}

func TestSeekWithOffset(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.Play(provider.Track{VideoID: "v1", Title: "Track", Duration: 200})

	err := engine.Seek(30)
	if err != nil {
		t.Fatalf("Seek(30) returned error: %v", err)
	}

	// Current track should still be set after seek
	current := engine.GetCurrentTrack()
	if current == nil || current.VideoID != "v1" {
		t.Fatal("current track should still be v1 after seek")
	}
}

func TestSeekClampsToBeforeEnd(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{offsets: make(chan time.Duration, 4)}
	engine := newTestEngine(t, prov, ext, pl, database)

	if err := engine.Play(provider.Track{VideoID: "v1", Title: "Track", Duration: 200}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-pl.offsets:
	case <-time.After(time.Second):
		t.Fatal("initial playback did not start")
	}

	if err := engine.Seek(200 * time.Second); err != nil {
		t.Fatal(err)
	}
	select {
	case off := <-pl.offsets:
		if off != 199*time.Second {
			t.Fatalf("seek to end should clamp to 199s, got %v", off)
		}
	case <-time.After(time.Second):
		t.Fatal("seek did not restart playback")
	}
}

func TestSeekNoTrackIsNoop(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	err := engine.Seek(10)
	if err != nil {
		t.Fatalf("Seek with no track returned error: %v", err)
	}
}

func TestPlayFromQueue(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{
		waitRelease: make(chan struct{}),
		waitDone:    make(chan struct{}),
	}
	engine := newTestEngine(t, prov, ext, pl, database)
	t.Cleanup(func() {
		engine.Stop()
		close(pl.waitRelease)
		<-pl.waitDone
	})

	engine.Queue(provider.Track{VideoID: "v1", Title: "Track 1"})
	engine.Queue(provider.Track{VideoID: "v2", Title: "Track 2"})
	engine.Queue(provider.Track{VideoID: "v3", Title: "Track 3"})

	if err := engine.PlayFromQueue(1); err != nil {
		t.Fatal(err)
	}

	current := engine.GetCurrentTrack()
	if current == nil || current.VideoID != "v2" {
		t.Fatalf("expected v2, got %v", current)
	}
}
