package engine

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestToggleLike(t *testing.T) {
	database := newTestDB(t)
	track := provider.Track{VideoID: "vid1", Title: "Test Track"}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	liked, err := engine.ToggleLike("vid1")
	if err != nil {
		t.Fatalf("ToggleLike error: %v", err)
	}
	if !liked {
		t.Fatal("expected track to be liked")
	}

	liked, err = engine.ToggleLike("vid1")
	if err != nil {
		t.Fatalf("ToggleLike error: %v", err)
	}
	if liked {
		t.Fatal("expected track to be unliked")
	}
}

func TestIsLiked(t *testing.T) {
	database := newTestDB(t)
	track := provider.Track{VideoID: "vid1", Title: "Test Track"}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	if engine.IsLiked("vid1") {
		t.Fatal("expected not liked initially")
	}

	if _, err := engine.ToggleLike("vid1"); err != nil {
		t.Fatal(err)
	}

	if !engine.IsLiked("vid1") {
		t.Fatal("expected liked after toggle")
	}
}

func TestGetLikedTracks(t *testing.T) {
	database := newTestDB(t)
	for _, id := range []string{"vid1", "vid2", "vid3"} {
		track := provider.Track{VideoID: id, Title: "Track"}
		if err := database.SaveTrack(track); err != nil {
			t.Fatal(err)
		}
		if _, err := database.ToggleLike(id); err != nil {
			t.Fatal(err)
		}
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	tracks, err := engine.GetLikedTracks()
	if err != nil {
		t.Fatalf("GetLikedTracks error: %v", err)
	}
	if len(tracks) != 3 {
		t.Fatalf("expected 3 liked tracks, got %d", len(tracks))
	}
}

func TestNewEngineCreatesDefaultState(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	if len(engine.GetQueue()) != 0 {
		t.Fatal("expected empty queue initially")
	}
	if engine.GetCurrentTrack() != nil {
		t.Fatal("expected nil current track initially")
	}
	if engine.GetState() != player.StateStopped {
		t.Fatal("expected stopped state initially")
	}
}
