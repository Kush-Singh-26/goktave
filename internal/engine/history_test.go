package engine

import (
	"context"
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type searchProvider struct {
	tracks []provider.Track
}

func (p *searchProvider) Search(_ context.Context, _ string) ([]provider.Track, error) {
	return p.tracks, nil
}
func (p *searchProvider) GetSuggestions(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}
func (p *searchProvider) GetUpNext(_ context.Context, _ string) ([]provider.Track, string, error) {
	return nil, "", nil
}
func (p *searchProvider) GetLyrics(_ context.Context, _ string) (string, error) {
	return "", nil
}

func TestSearchStoresQuery(t *testing.T) {
	database := newTestDB(t)
	prov := &searchProvider{
		tracks: []provider.Track{
			{VideoID: "r1", Title: "Result 1"},
		},
	}
	engine := newTestEngine(t, prov, &fakeExtractor{}, &fakePlayer{}, database)

	_, err := engine.Search(t.Context(), "test query")
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}

	history, err := engine.GetSearchHistory(10)
	if err != nil {
		t.Fatalf("GetSearchHistory error: %v", err)
	}
	if len(history) != 1 || history[0] != "test query" {
		t.Fatalf("expected search history to contain 'test query', got %v", history)
	}
}

func TestSearchEnrichesResults(t *testing.T) {
	database := newTestDB(t)
	// Pre-save a track with a local path
	existing := provider.Track{VideoID: "r1", Title: "Result 1", LocalPath: "/tmp/test.webm"}
	if err := database.SaveTrack(existing); err != nil {
		t.Fatal(err)
	}

	prov := &searchProvider{
		tracks: []provider.Track{
			{VideoID: "r1", Title: "Result 1"},
		},
	}
	engine := newTestEngine(t, prov, &fakeExtractor{}, &fakePlayer{}, database)

	tracks, err := engine.Search(t.Context(), "test")
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(tracks) != 1 {
		t.Fatalf("expected 1 result, got %d", len(tracks))
	}
	if tracks[0].LocalPath != "/tmp/test.webm" {
		t.Fatalf("expected enriched local path, got %q", tracks[0].LocalPath)
	}
}

func TestGetSuggestions(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	engine := newTestEngine(t, prov, &fakeExtractor{}, &fakePlayer{}, database)

	suggestions, err := engine.GetSuggestions(t.Context(), "test")
	if err != nil {
		t.Fatalf("GetSuggestions error: %v", err)
	}
	_ = suggestions // fake returns nil
}

func TestGetHistory(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	engine := newTestEngine(t, prov, &fakeExtractor{}, &fakePlayer{}, database)

	history, err := engine.GetHistory(10)
	if err != nil {
		t.Fatalf("GetHistory error: %v", err)
	}
	if len(history) != 0 {
		t.Fatalf("expected empty history, got %d", len(history))
	}
}
