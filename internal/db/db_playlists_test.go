package db

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestCreateDeletePlaylist(t *testing.T) {
	database := newTestDB(t)

	if err := database.CreatePlaylist("my playlist"); err != nil {
		t.Fatal(err)
	}

	playlists, err := database.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if len(playlists) != 1 {
		t.Fatalf("len(playlists) = %d, want 1", len(playlists))
	}
	if playlists[0].Name != "my playlist" {
		t.Fatalf("Name = %q, want %q", playlists[0].Name, "my playlist")
	}

	if err := database.DeletePlaylist("my playlist"); err != nil {
		t.Fatal(err)
	}

	playlists, err = database.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if len(playlists) != 0 {
		t.Fatalf("len(playlists) = %d after delete, want 0", len(playlists))
	}
}

func TestAddRemoveTrackFromPlaylist(t *testing.T) {
	database := newTestDB(t)

	database.SaveTrack(provider.Track{VideoID: "vid1", Title: "T1"})
	database.SaveTrack(provider.Track{VideoID: "vid2", Title: "T2"})
	database.CreatePlaylist("test")

	if err := database.AddTrackToPlaylist("test", "vid1"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddTrackToPlaylist("test", "vid2"); err != nil {
		t.Fatal(err)
	}

	tracks, err := database.GetPlaylistTracks("test")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 {
		t.Fatalf("len(tracks) = %d, want 2", len(tracks))
	}

	if err := database.RemoveTrackFromPlaylist("test", "vid1"); err != nil {
		t.Fatal(err)
	}

	tracks, err = database.GetPlaylistTracks("test")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("len(tracks) = %d after remove, want 1", len(tracks))
	}
	if tracks[0].VideoID != "vid2" {
		t.Fatalf("remaining track = %s, want vid2", tracks[0].VideoID)
	}
}

func TestPlaylistDuplicateTrackIgnored(t *testing.T) {
	database := newTestDB(t)

	database.SaveTrack(provider.Track{VideoID: "vid1", Title: "T1"})
	database.CreatePlaylist("test")
	database.AddTrackToPlaylist("test", "vid1")
	database.AddTrackToPlaylist("test", "vid1")

	tracks, err := database.GetPlaylistTracks("test")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("duplicate should be ignored, got %d tracks", len(tracks))
	}
}

func TestGetPlaylistTracksNotFound(t *testing.T) {
	database := newTestDB(t)

	_, err := database.GetPlaylistTracks("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing playlist")
	}
}

func TestGetPlaylistTracksResolvesMetadata(t *testing.T) {
	database := newTestDB(t)

	database.SaveTrack(provider.Track{VideoID: "v1", Title: "Song One", Artist: "Artist A"})
	database.SaveTrack(provider.Track{VideoID: "v2", Title: "Song Two", Artist: "Artist B"})
	database.CreatePlaylist("mix")
	database.AddTrackToPlaylist("mix", "v1")
	database.AddTrackToPlaylist("mix", "v2")

	tracks, err := database.GetPlaylistTracks("mix")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 {
		t.Fatalf("len(tracks) = %d, want 2", len(tracks))
	}
	if tracks[0].Title != "Song One" {
		t.Fatalf("first track Title = %q, want %q", tracks[0].Title, "Song One")
	}
	if tracks[1].Artist != "Artist B" {
		t.Fatalf("second track Artist = %q, want %q", tracks[1].Artist, "Artist B")
	}
}
