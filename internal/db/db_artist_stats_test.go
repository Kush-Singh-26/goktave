package db

import (
	"testing"
)

func TestGetArtistStatsDefault(t *testing.T) {
	database := newTestDB(t)

	stats, err := database.GetArtistStats("Unknown Artist")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalPlays != 0 {
		t.Fatalf("TotalPlays = %d, want 0", stats.TotalPlays)
	}
	if stats.Artist != "Unknown Artist" {
		t.Fatalf("Artist = %q, want %q", stats.Artist, "Unknown Artist")
	}
}

func TestUpdateArtistStats(t *testing.T) {
	database := newTestDB(t)

	database.UpdateArtistStats("Artist A", true, false)
	database.UpdateArtistStats("Artist A", true, true)
	database.UpdateArtistStats("Artist A", true, false)

	stats, err := database.GetArtistStats("Artist A")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalPlays != 3 {
		t.Fatalf("TotalPlays = %d, want 3", stats.TotalPlays)
	}
	if stats.LikedTracks != 1 {
		t.Fatalf("LikedTracks = %d, want 1", stats.LikedTracks)
	}
	if stats.LastPlayedAt == 0 {
		t.Fatal("LastPlayedAt should be set")
	}
}

func TestUpdateArtistStatsEmptyIgnored(t *testing.T) {
	database := newTestDB(t)

	if err := database.UpdateArtistStats("", true, false); err != nil {
		t.Fatal(err)
	}

	stats, err := database.GetArtistStats("")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalPlays != 0 {
		t.Fatalf("empty artist should not be updated, got TotalPlays = %d", stats.TotalPlays)
	}
}

func TestGetTopArtists(t *testing.T) {
	database := newTestDB(t)

	database.UpdateArtistStats("A", true, false)
	database.UpdateArtistStats("A", true, false)
	database.UpdateArtistStats("A", true, false)
	database.UpdateArtistStats("B", true, false)
	database.UpdateArtistStats("B", true, false)

	top, err := database.GetTopArtists(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 {
		t.Fatalf("len(top) = %d, want 2", len(top))
	}
	if top[0].Artist != "A" || top[0].TotalPlays != 3 {
		t.Fatalf("top[0] = %+v, want A with 3 plays", top[0])
	}
	if top[1].Artist != "B" || top[1].TotalPlays != 2 {
		t.Fatalf("top[1] = %+v, want B with 2 plays", top[1])
	}
}
