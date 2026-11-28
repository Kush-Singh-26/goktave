package backend

import (
	"path/filepath"
	"testing"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
)

// TestGUISettingsSurviveRestart saves a settings struct and reads it back the
// way a relaunch does, so a field the frontends write but the restore forgets
// fails here.
func TestGUISettingsSurviveRestart(t *testing.T) {
	database, err := db.New(filepath.Join(t.TempDir(), "goktave.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	saved := config.Default()
	applySavedConfig(saved, config.Config{
		MaxCacheSizeGB:      3.5,
		Theme:               "Nord",
		AccentOverride:      "#FF5A36",
		VizMode:             2,
		AlbumColorAccent:    true,
		LyricsOffsetMS:      -500,
		RecommendationMode:  "discover",
		ListenBrainzEnabled: true,
		ListenBrainzToken:   "token",
	})
	if err := database.SaveConfig(saved); err != nil {
		t.Fatal(err)
	}

	var loaded config.Config
	if err := database.GetState("config", &loaded); err != nil {
		t.Fatal(err)
	}
	got := config.Default()
	applySavedConfig(got, loaded)

	if !got.AlbumColorAccent {
		t.Error("album colour accent was not restored")
	}
	if got.LyricsOffsetMS != -500 {
		t.Errorf("lyrics offset = %d, want -500", got.LyricsOffsetMS)
	}
	if got.RecommendationMode != "discover" {
		t.Errorf("recommendation mode = %q, want discover", got.RecommendationMode)
	}
	if got.ScoringWeights != config.DiscoverScoringWeights() {
		t.Error("recommendation weights do not match the restored mode")
	}
	if !got.ListenBrainzEnabled || got.ListenBrainzToken != "token" {
		t.Error("listenbrainz settings were not restored")
	}
	if got.Theme != "Nord" || got.AccentOverride != "#FF5A36" || got.VizMode != 2 || got.MaxCacheSizeGB != 3.5 {
		t.Error("frontend settings were not restored")
	}
}
