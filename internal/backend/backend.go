package backend

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/engine"
	"github.com/Kush-Singh-26/goktave/internal/extractor"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type Backend struct {
	Config *config.Config
	DB     *db.DB
	Engine *engine.DefaultEngine
	Player *player.Player
}

func CheckDependencies(cfg *config.Config) error {
	deps := map[string]string{
		"ffmpeg": "ffmpeg",
		"yt-dlp": cfg.YtDlpPath,
	}
	for name, bin := range deps {
		if _, err := exec.LookPath(bin); err != nil {
			hint := ""
			if name == "yt-dlp" && cfg.YtDlpPath != "yt-dlp" {
				hint = fmt.Sprintf(" (YTDLP_PATH=%s)", cfg.YtDlpPath)
			}
			return fmt.Errorf("%s not found%s. Please install it", name, hint)
		}
	}
	return nil
}

func New(cfg *config.Config) (*Backend, error) {
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	var savedCfg config.Config
	if err := database.GetState("config", &savedCfg); err == nil {
		applySavedConfig(cfg, savedCfg)
	}

	speaker, err := player.NewSpeaker(cfg)
	if err != nil {
		database.Close()
		return nil, fmt.Errorf("initialize audio: %w", err)
	}
	pl := player.New(speaker)

	prov := provider.NewYTMusicProvider(cfg.YTMusicKey)
	ext := extractor.NewCachedExtractor(extractor.New(cfg), 4*time.Hour)
	eng := engine.New(cfg, prov, ext, pl, database)

	return &Backend{Config: cfg, DB: database, Engine: eng, Player: pl}, nil
}

// applySavedConfig copies the settings the frontends persist over the
// defaults built by config.Default.
func applySavedConfig(cfg *config.Config, saved config.Config) {
	cfg.MaxCacheSizeGB = saved.MaxCacheSizeGB
	cfg.Theme = saved.Theme
	cfg.AccentOverride = saved.AccentOverride
	cfg.VizMode = saved.VizMode
	cfg.AlbumColorAccent = saved.AlbumColorAccent
	cfg.LyricsOffsetMS = saved.LyricsOffsetMS
	cfg.RecommendationMode = saved.RecommendationMode
	cfg.ScoringWeights = config.ScoringWeightsForMode(saved.RecommendationMode)
	cfg.ListenBrainzEnabled = saved.ListenBrainzEnabled
	cfg.ListenBrainzToken = saved.ListenBrainzToken
}

func (b *Backend) Close() {
	if b == nil {
		return
	}
	if b.Engine != nil {
		b.Engine.Stop()
	}
	if b.Player != nil {
		b.Player.Stop()
	}
	if b.DB != nil {
		b.DB.Close()
	}
}
