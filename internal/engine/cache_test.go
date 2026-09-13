package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

func TestDeleteDownload(t *testing.T) {
	database := newTestDB(t)
	track := provider.Track{VideoID: "vid1", Title: "Test Track"}
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := newTestEngine(t, prov, ext, pl, database)

	// No local path set, should return nil
	if err := engine.DeleteDownload("vid1"); err != nil {
		t.Fatalf("DeleteDownload with no local path: %v", err)
	}

	// Set a local path and create a dummy file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.webm")
	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
	track.LocalPath = tmpFile
	if err := database.SaveTrack(track); err != nil {
		t.Fatal(err)
	}

	if err := engine.DeleteDownload("vid1"); err != nil {
		t.Fatalf("DeleteDownload error: %v", err)
	}

	if _, err := os.Stat(tmpFile); !os.IsNotExist(err) {
		t.Fatal("expected file to be deleted")
	}
}

func TestClearCache(t *testing.T) {
	database := newTestDB(t)
	tmpDir := t.TempDir()

	// Create dummy downloaded files
	for _, name := range []string{"vid1.webm", "vid2.webm"} {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte("audio"), 0644); err != nil {
			t.Fatal(err)
		}
		track := provider.Track{VideoID: name[:4], Title: "Track", LocalPath: path}
		if err := database.SaveTrack(track); err != nil {
			t.Fatal(err)
		}
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	cfg := newTestConfig(t)
	cfg.AudioCacheDir = tmpDir
	engine := New(cfg, prov, ext, pl, database)

	if err := engine.ClearCache(); err != nil {
		t.Fatalf("ClearCache error: %v", err)
	}

	for _, name := range []string{"vid1.webm", "vid2.webm"} {
		path := filepath.Join(tmpDir, name)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be deleted", name)
		}
	}
}

func TestGetCacheSize(t *testing.T) {
	database := newTestDB(t)
	tmpDir := t.TempDir()

	// Create a dummy file
	path := filepath.Join(tmpDir, "test.webm")
	data := make([]byte, 1024)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	cfg := newTestConfig(t)
	cfg.AudioCacheDir = tmpDir
	engine := New(cfg, prov, ext, pl, database)

	size := engine.GetCacheSize()
	if size != 1024 {
		t.Fatalf("expected cache size 1024, got %d", size)
	}
}
