package db

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestSaveAndGetTrack(t *testing.T) {
	database := newTestDB(t)

	track := provider.Track{
		VideoID: "abc123",
		Title:   "Test Song",
		Artist:  "Test Artist",
		Album:   "Test Album",
	}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	got, err := database.GetTrack("abc123")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Test Song" {
		t.Fatalf("Title = %q, want %q", got.Title, "Test Song")
	}
	if got.Artist != "Test Artist" {
		t.Fatalf("Artist = %q, want %q", got.Artist, "Test Artist")
	}
}

func TestSaveTrackOverwrites(t *testing.T) {
	database := newTestDB(t)

	database.SaveTrack(provider.Track{VideoID: "v1", Title: "Original"})
	database.SaveTrack(provider.Track{VideoID: "v1", Title: "Updated"})

	got, err := database.GetTrack("v1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Updated" {
		t.Fatalf("Title = %q, want %q", got.Title, "Updated")
	}
}

func TestGetTrackNotFound(t *testing.T) {
	database := newTestDB(t)

	_, err := database.GetTrack("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing track")
	}
}
