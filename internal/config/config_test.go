package config

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.SampleRate != 44100 {
		t.Errorf("expected 44100, got %d", cfg.SampleRate)
	}
	if cfg.BufferSize != 100*time.Millisecond {
		t.Errorf("expected 100ms, got %v", cfg.BufferSize)
	}
	if cfg.YtDlpPath != "yt-dlp" {
		t.Errorf("expected yt-dlp, got %s", cfg.YtDlpPath)
	}
}

func TestDefaultScoringWeights(t *testing.T) {
	w := DefaultScoringWeights()
	if w.LikedTrackBoost != 80 {
		t.Errorf("LikedTrackBoost = %d, want 80", w.LikedTrackBoost)
	}
	if w.LikedArtistBoost != 35 {
		t.Errorf("LikedArtistBoost = %d, want 35", w.LikedArtistBoost)
	}
	if w.CachedBoost != 10 {
		t.Errorf("CachedBoost = %d, want 10", w.CachedBoost)
	}
	if w.CompletedBoost != 20 {
		t.Errorf("CompletedBoost = %d, want 20", w.CompletedBoost)
	}
	if w.RecentSkipPenalty != 75 {
		t.Errorf("RecentSkipPenalty = %d, want 75", w.RecentSkipPenalty)
	}
	if w.Played1hPenalty != 100 {
		t.Errorf("Played1hPenalty = %d, want 100", w.Played1hPenalty)
	}
	if w.SameArtistPenalty != 20 {
		t.Errorf("SameArtistPenalty = %d, want 20", w.SameArtistPenalty)
	}
	if w.ArtistStreakPenalty != 50 {
		t.Errorf("ArtistStreakPenalty = %d, want 50", w.ArtistStreakPenalty)
	}
}

func TestFamiliarScoringWeights(t *testing.T) {
	w := FamiliarScoringWeights()
	d := DefaultScoringWeights()

	if w.LikedTrackBoost <= d.LikedTrackBoost {
		t.Errorf("Familiar LikedTrackBoost %d should be > Default %d", w.LikedTrackBoost, d.LikedTrackBoost)
	}
	if w.LikedArtistBoost <= d.LikedArtistBoost {
		t.Errorf("Familiar LikedArtistBoost %d should be > Default %d", w.LikedArtistBoost, d.LikedArtistBoost)
	}
	if w.SameArtistPenalty >= d.SameArtistPenalty {
		t.Errorf("Familiar SameArtistPenalty %d should be < Default %d", w.SameArtistPenalty, d.SameArtistPenalty)
	}
}

func TestDiscoverScoringWeights(t *testing.T) {
	w := DiscoverScoringWeights()
	d := DefaultScoringWeights()

	if w.LikedTrackBoost >= d.LikedTrackBoost {
		t.Errorf("Discover LikedTrackBoost %d should be < Default %d", w.LikedTrackBoost, d.LikedTrackBoost)
	}
	if w.SameArtistPenalty <= d.SameArtistPenalty {
		t.Errorf("Discover SameArtistPenalty %d should be > Default %d", w.SameArtistPenalty, d.SameArtistPenalty)
	}
	if w.ArtistStreakPenalty <= d.ArtistStreakPenalty {
		t.Errorf("Discover ArtistStreakPenalty %d should be > Default %d", w.ArtistStreakPenalty, d.ArtistStreakPenalty)
	}
}

func TestWeightPresetsDiffer(t *testing.T) {
	d := DefaultScoringWeights()
	f := FamiliarScoringWeights()
	disc := DiscoverScoringWeights()

	if d == f || d == disc || f == disc {
		t.Error("all three weight presets should produce different values")
	}
}
