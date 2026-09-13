package engine

import (
	"testing"
)

func TestSetGetVolume(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	engine.SetVolume(0.5)
	if engine.GetVolume() != 0.5 {
		t.Fatalf("GetVolume = %f, want 0.5", engine.GetVolume())
	}

	engine.SetVolume(0.0)
	if engine.GetVolume() != 0.0 {
		t.Fatalf("GetVolume = %f, want 0.0", engine.GetVolume())
	}

	engine.SetVolume(1.5)
	if engine.GetVolume() != 1.5 {
		t.Fatalf("GetVolume = %f, want 1.5", engine.GetVolume())
	}
}
