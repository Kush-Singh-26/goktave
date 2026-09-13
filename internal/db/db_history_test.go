package db

import (
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestAddToHistory(t *testing.T) {
	database := newTestDB(t)

	tracks := []provider.Track{
		{VideoID: "v1", Title: "Track 1"},
		{VideoID: "v2", Title: "Track 2"},
		{VideoID: "v3", Title: "Track 3"},
	}
	for _, tr := range tracks {
		if err := database.AddToHistory(tr); err != nil {
			t.Fatal(err)
		}
	}

	history, err := database.GetHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 3 {
		t.Fatalf("len(history) = %d, want 3", len(history))
	}
	if history[0].VideoID != "v3" {
		t.Fatalf("newest should be first, got %s", history[0].VideoID)
	}
	if history[2].VideoID != "v1" {
		t.Fatalf("oldest should be last, got %s", history[2].VideoID)
	}
}

func TestGetHistoryRespectsLimit(t *testing.T) {
	database := newTestDB(t)

	for i := range 5 {
		database.AddToHistory(provider.Track{VideoID: "v"})
		_ = i
	}

	history, err := database.GetHistory(3)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 3 {
		t.Fatalf("len(history) = %d, want 3", len(history))
	}
}

func TestAddSearch(t *testing.T) {
	database := newTestDB(t)

	if err := database.AddSearch("rock music"); err != nil {
		t.Fatal(err)
	}
	if err := database.AddSearch("jazz"); err != nil {
		t.Fatal(err)
	}

	history, err := database.GetSearchHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("len(history) = %d, want 2", len(history))
	}
	if history[0] != "jazz" {
		t.Fatalf("newest should be first, got %s", history[0])
	}
}

func TestAddSearchEmptyIgnored(t *testing.T) {
	database := newTestDB(t)

	if err := database.AddSearch(""); err != nil {
		t.Fatal(err)
	}

	history, err := database.GetSearchHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("empty search should not be stored, got %d", len(history))
	}
}

func TestGetSearchHistoryDeduplicates(t *testing.T) {
	database := newTestDB(t)

	database.AddSearch("rock")
	database.AddSearch("jazz")
	database.AddSearch("rock")

	history, err := database.GetSearchHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("len(history) = %d, want 2 (deduped)", len(history))
	}
}
