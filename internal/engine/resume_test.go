package engine

import (
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestResumePositionRoundTrip(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)

	eng.currentTrack = &provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.SaveResumePosition(42 * time.Second)

	if got := eng.ResumePosition("v1"); got != 42*time.Second {
		t.Fatalf("ResumePosition = %v, want 42s", got)
	}
	if got := eng.ResumePosition("other"); got != 0 {
		t.Fatalf("ResumePosition for another track = %v, want 0", got)
	}
}

func TestResumePositionIgnoresTrackEnd(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)

	eng.currentTrack = &provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.SaveResumePosition(198 * time.Second)

	if got := eng.ResumePosition("v1"); got != 0 {
		t.Fatalf("ResumePosition near the end = %v, want 0", got)
	}
}

func TestFinishedTrackClearsResumePosition(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)

	eng.currentTrack = &provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.currentTrackStart = time.Now().Add(-60 * time.Second)
	eng.SaveResumePosition(60 * time.Second)
	eng.finishCurrentPlaybackLocked(db.PlaybackEndCompleted, true)

	if got := eng.ResumePosition("v1"); got != 0 {
		t.Fatalf("finished track kept a resume position of %v", got)
	}
}

func TestStopKeepsResumePosition(t *testing.T) {
	database := newTestDB(t)
	pl := &fakePlayer{state: player.StatePlaying}
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, pl, database)

	track := provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.currentTrack = &track
	eng.currentTrackStart = time.Now().Add(-30 * time.Second)
	eng.SaveResumePosition(30 * time.Second)

	eng.Stop()

	if got := eng.ResumePosition("v1"); got != 30*time.Second {
		t.Fatalf("quitting wiped the resume position: got %v, want 30s", got)
	}
}

func TestStopSavesCurrentPosition(t *testing.T) {
	database := newTestDB(t)
	pl := &fakePlayer{state: player.StatePlaying, pos: 75 * time.Second}
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, pl, database)

	track := provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.currentTrack = &track
	eng.currentTrackStart = time.Now().Add(-75 * time.Second)

	eng.Stop()

	if got := eng.ResumePosition("v1"); got != 75*time.Second {
		t.Fatalf("Stop saved %v, want the player's 75s", got)
	}
}

func TestTogglePauseResumesFromSavedPosition(t *testing.T) {
	database := newTestDB(t)
	pl := &fakePlayer{offsets: make(chan time.Duration, 1)}
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, pl, database)

	track := provider.Track{VideoID: "v1", Title: "Track", Duration: 200}
	eng.currentTrack = &track
	eng.SaveResumePosition(30 * time.Second)
	pl.state = player.StateStopped

	eng.TogglePause()

	select {
	case off := <-pl.offsets:
		if off != 30*time.Second {
			t.Fatalf("resumed at %v, want 30s", off)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("resume never reached the player")
	}
}

func TestStopAfterCurrentStopsAtTrackEnd(t *testing.T) {
	database := newTestDB(t)
	pl := &fakePlayer{state: player.StatePlaying}
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, pl, database)

	eng.Queue(provider.Track{VideoID: "next", Title: "Next"})
	cur := provider.Track{VideoID: "cur", Title: "Current", Duration: 100}
	eng.currentTrack = &cur
	eng.currentTrackStart = time.Now().Add(-90 * time.Second)
	eng.SetStopAfterCurrent(true)

	if err := eng.nextWithEndReason(db.PlaybackEndCompleted); err != nil {
		t.Fatal(err)
	}

	if got := eng.GetCurrentTrack(); got == nil || got.VideoID != "cur" {
		t.Fatal("track advanced despite stop-after-current")
	}
	if pl.state != player.StateStopped {
		t.Fatalf("player state = %v, want stopped", pl.state)
	}
	if eng.StopAfterCurrent() {
		t.Fatal("stop-after-current flag should clear after it fires")
	}
	if len(eng.GetQueue()) != 1 {
		t.Fatal("queue should be preserved")
	}
}

func TestStopAfterCurrentIgnoresManualSkip(t *testing.T) {
	database := newTestDB(t)
	pl := &fakePlayer{state: player.StatePlaying}
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, pl, database)

	eng.Queue(provider.Track{VideoID: "next", Title: "Next"})
	cur := provider.Track{VideoID: "cur", Title: "Current", Duration: 100}
	eng.currentTrack = &cur
	eng.SetStopAfterCurrent(true)

	if err := eng.Next(); err != nil {
		t.Fatal(err)
	}

	if got := eng.GetCurrentTrack(); got == nil || got.VideoID != "next" {
		t.Fatal("manual skip should still advance even with stop-after-current set")
	}
}
