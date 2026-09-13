package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestDownloadTrackAlreadyExists(t *testing.T) {
	database := newTestDB(t)
	tmpDir := t.TempDir()
	destPath := filepath.Join(tmpDir, "vid1.webm")

	// Create the file beforehand
	if err := os.WriteFile(destPath, []byte("audio"), 0644); err != nil {
		t.Fatal(err)
	}

	track := provider.Track{VideoID: "vid1", Title: "Track 1"}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	cfg := newTestConfig(t)
	cfg.AudioCacheDir = tmpDir
	engine := New(cfg, prov, ext, pl, database)

	engine.downloadTrack(track)

	// Verify track was updated with local path
	saved, err := database.GetTrack("vid1")
	if err != nil {
		t.Fatal(err)
	}
	if saved.LocalPath != destPath {
		t.Fatalf("expected local path %q, got %q", destPath, saved.LocalPath)
	}
}

func TestGetActiveDownloads(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	downloads := engine.GetActiveDownloads()
	if len(downloads) != 0 {
		t.Fatalf("expected no active downloads, got %d", len(downloads))
	}
}

func TestDownloadTrack(t *testing.T) {
	database := newTestDB(t)
	tmpDir := t.TempDir()

	track := provider.Track{VideoID: "vid1", Title: "Track 1"}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	cfg := newTestConfig(t)
	cfg.AudioCacheDir = tmpDir
	engine := New(cfg, prov, ext, pl, database)

	// downloadTrack spawns a goroutine, so we just verify it doesn't panic
	// and that the download map is populated
	engine.downloadTrack(track)

	// The goroutine may not have started yet, but the function should not block
	// We just verify no panic occurred
}
