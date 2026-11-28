package engine

import (
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestAvoidArtistRanksCandidateLast(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)
	eng.AvoidArtist("Bad Artist")

	seed := provider.Track{VideoID: "seed", Title: "Seed", Artist: "Seed Artist"}
	got := eng.recommender.RankCandidates(seed, []provider.Track{
		{VideoID: "bad", Title: "Bad", Artist: "Bad Artist"},
		{VideoID: "good", Title: "Good", Artist: "Good Artist"},
	}, nil, 2)

	if len(got) != 2 {
		t.Fatalf("got %d tracks, want 2", len(got))
	}
	if got[0].VideoID != "good" {
		t.Fatalf("avoided artist ranked first: %+v", got)
	}
}

func TestTrackBiasOutranksProviderOrder(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)
	eng.SetTrackBias("second", biasStep)

	seed := provider.Track{VideoID: "seed", Title: "Seed", Artist: "Seed Artist"}
	got := eng.recommender.RankCandidates(seed, []provider.Track{
		{VideoID: "first", Title: "First", Artist: "A"},
		{VideoID: "second", Title: "Second", Artist: "B"},
	}, nil, 2)

	if got[0].VideoID != "second" {
		t.Fatalf("biased track did not move up: %+v", got)
	}
}

func TestFeedbackPersists(t *testing.T) {
	database := newTestDB(t)
	eng := newTestEngine(t, &fakeRecommendationProvider{}, &fakeExtractor{}, &fakePlayer{}, database)

	eng.AvoidArtist("Some Artist")
	if !eng.IsArtistAvoided("Some Artist") {
		t.Fatal("avoided artist was not saved")
	}
	eng.AllowArtist("Some Artist")
	if eng.IsArtistAvoided("Some Artist") {
		t.Fatal("artist is still avoided after allowing it")
	}

	eng.SetTrackBias("vid", biasStep)
	if got := eng.TrackBias("vid"); got != biasStep {
		t.Fatalf("TrackBias = %d, want %d", got, biasStep)
	}
}

func TestStartRadioFillsQueue(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{tracks: []provider.Track{
		{VideoID: "seed", Title: "Seed", Artist: "A"},
		{VideoID: "radio1", Title: "Radio 1", Artist: "B"},
		{VideoID: "radio2", Title: "Radio 2", Artist: "C"},
	}}
	eng := newTestEngine(t, prov, &fakeExtractor{}, &fakePlayer{}, database)

	seed := provider.Track{VideoID: "seed", Title: "Seed", Artist: "A"}
	eng.currentTrack = &seed
	if err := eng.StartRadio(seed); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(eng.GetQueue()) > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("start radio did not fill the queue")
}
