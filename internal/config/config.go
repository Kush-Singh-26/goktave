package config

import (
	"os"
	"path/filepath"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type Config struct {
	// Paths
	ConfigDir     string
	QueuePath     string
	DBPath        string
	AudioCacheDir string

	// Player settings
	SampleRate   int
	ChannelCount int
	BufferSize   time.Duration

	// Extractor settings
	YtDlpPath string

	// Provider settings
	YTMusicKey string

	// Recommendation settings
	RecommendationMode string // "balanced", "familiar", or "discover"
	ScoringWeights     ScoringWeights

	// Resilience settings
	CircuitBreakerThreshold int
	CircuitBreakerWindow    time.Duration
	RetryAttempts           int

	// Download/Preload settings
	DownloadTimeout  time.Duration
	PreloadTimeout   time.Duration
	PreloadThreshold float64

	// Playback settings
	HistorySize int

	// UI settings
	VolumeStep float64

	// GUI settings
	LyricsOffsetMS   int  // lyric highlight offset, milliseconds
	AlbumColorAccent bool // derive the accent colour from artwork

	// Scrobbling
	ListenBrainzEnabled bool
	ListenBrainzToken   string

	// Cache settings
	MaxCacheSizeGB float64
	Theme          string
	AccentOverride string
	VizMode        int
}

// ScoringWeights controls the relative importance of different signals
// in the recommendation engine.
type ScoringWeights struct {
	LikedTrackBoost     int
	LikedArtistBoost    int
	CachedBoost         int
	CompletedBoost      int
	RecentSkipPenalty   int
	Played1hPenalty     int
	Played24hPenalty    int
	PlayedRecentPenalty int
	SameArtistPenalty   int
	ArtistStreakPenalty int
}

// DefaultScoringWeights returns the default balanced scoring weights.
func DefaultScoringWeights() ScoringWeights {
	return ScoringWeights{
		LikedTrackBoost:     80,
		LikedArtistBoost:    35,
		CachedBoost:         10,
		CompletedBoost:      20,
		RecentSkipPenalty:   75,
		Played1hPenalty:     100,
		Played24hPenalty:    35,
		PlayedRecentPenalty: 10,
		SameArtistPenalty:   20,
		ArtistStreakPenalty: 50,
	}
}

// ScoringWeightsForMode returns the weights a recommendation mode uses,
// defaulting to balanced.
func ScoringWeightsForMode(mode string) ScoringWeights {
	switch mode {
	case "familiar":
		return FamiliarScoringWeights()
	case "discover":
		return DiscoverScoringWeights()
	default:
		return DefaultScoringWeights()
	}
}

// FamiliarScoringWeights returns weights biased toward known favorites.
func FamiliarScoringWeights() ScoringWeights {
	w := DefaultScoringWeights()
	w.LikedTrackBoost = 120
	w.LikedArtistBoost = 50
	w.CompletedBoost = 30
	w.SameArtistPenalty = 10
	w.ArtistStreakPenalty = 25
	return w
}

// DiscoverScoringWeights returns weights biased toward new discovery.
func DiscoverScoringWeights() ScoringWeights {
	w := DefaultScoringWeights()
	w.LikedTrackBoost = 40
	w.LikedArtistBoost = 15
	w.CompletedBoost = 10
	w.SameArtistPenalty = 50
	w.ArtistStreakPenalty = 100
	return w
}

func Default() *Config {
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".config", "goktave")
	_ = os.MkdirAll(configDir, 0755)

	cacheDir, _ := os.UserCacheDir()
	if cacheDir == "" {
		cacheDir = filepath.Join(home, ".cache")
	}
	audioCacheDir := filepath.Join(cacheDir, "goktave", "audio")
	_ = os.MkdirAll(audioCacheDir, 0755)

	return &Config{
		ConfigDir:               configDir,
		QueuePath:               filepath.Join(configDir, "queue.json"),
		DBPath:                  filepath.Join(configDir, "goktave.db"),
		AudioCacheDir:           audioCacheDir,
		SampleRate:              48000,
		ChannelCount:            2,
		BufferSize:              100 * time.Millisecond,
		YtDlpPath:               getEnv("YTDLP_PATH", "yt-dlp"),
		YTMusicKey:              provider.DefaultAPIKey,
		MaxCacheSizeGB:          1.0,
		Theme:                   "Terracotta (Default)",
		RecommendationMode:      "balanced",
		ScoringWeights:          DefaultScoringWeights(),
		CircuitBreakerThreshold: 3,
		CircuitBreakerWindow:    60 * time.Second,
		RetryAttempts:           3,
		DownloadTimeout:         5 * time.Minute,
		PreloadTimeout:          15 * time.Second,
		PreloadThreshold:        0.90,
		HistorySize:             50,
		VolumeStep:              0.05,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
