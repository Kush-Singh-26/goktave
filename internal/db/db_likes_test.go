package db

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestToggleLike(t *testing.T) {
	database := newTestDB(t)

	liked, err := database.ToggleLike("vid1")
	if err != nil {
		t.Fatal(err)
	}
	if !liked {
		t.Fatal("first toggle should like")
	}

	liked, err = database.ToggleLike("vid1")
	if err != nil {
		t.Fatal(err)
	}
	if liked {
		t.Fatal("second toggle should unlike")
	}
}

func TestIsLiked(t *testing.T) {
	database := newTestDB(t)

	if database.IsLiked("vid1") {
		t.Fatal("should not be liked before toggle")
	}

	database.ToggleLike("vid1")

	if !database.IsLiked("vid1") {
		t.Fatal("should be liked after toggle")
	}
}

func TestGetLikedTracks(t *testing.T) {
	database := newTestDB(t)

	tracks := []provider.Track{
		{VideoID: "a1", Title: "A1", Artist: "Artist A"},
		{VideoID: "b2", Title: "B2", Artist: "Artist B"},
		{VideoID: "c3", Title: "C3", Artist: "Artist C"},
	}
	for _, tr := range tracks {
		if err := database.SaveTrack(tr); err != nil {
			t.Fatal(err)
		}
	}

	database.ToggleLike("a1")
	database.ToggleLike("c3")

	liked, err := database.GetLikedTracks()
	if err != nil {
		t.Fatal(err)
	}
	if len(liked) != 2 {
		t.Fatalf("len(liked) = %d, want 2", len(liked))
	}

	ids := make(map[string]bool)
	for _, tr := range liked {
		ids[tr.VideoID] = true
	}
	if !ids["a1"] || !ids["c3"] {
		t.Fatalf("unexpected liked tracks: %v", liked)
	}
}
