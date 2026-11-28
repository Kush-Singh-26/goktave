package engine

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/extractor"
	"github.com/Kush-Singh-26/goktave/internal/mpris"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

// Engine defines the high-level API exposed to the TUI layer.
type Engine interface {
	Search(ctx context.Context, query string) ([]provider.Track, error)
	GetSuggestions(ctx context.Context, input string) ([]string, error)
	Play(track provider.Track) error
	Queue(track provider.Track)
	Next() error
	Prev() error
	Stop()
	TogglePause() bool
	Seek(offset time.Duration) error
	ToggleLike(videoID string) (bool, error)
	IsLiked(videoID string) bool
	GetLikedTracks() ([]provider.Track, error)
	GetHistory(limit int) ([]provider.Track, error)
	GetSearchHistory(limit int) ([]string, error)
	SetVolume(v float64)
	GetVolume() float64
	GetQueue() []provider.Track
	GetCurrentTrack() *provider.Track
	GetState() player.State
	GetPlayPosition() time.Duration
	IsPreloading() bool
	Preload()
	HasPreloaded(id string) bool
	RemoveFromQueue(index int)
	ClearQueue()
	MoveInQueue(fromIndex, toIndex int)
	Shuffle()
	SmartShuffle()
	SetMPRIS(m *mpris.Manager)
	UpdateMPRISPosition()
	PlayFromQueue(index int) error
	GetLyrics() string
	GetVisualizerBars(n int) []float64
	GetThumbnailArt(track provider.Track, cols int) (string, error)
	GetTrack(videoID string) (*provider.Track, error)
	CreatePlaylist(name string) error
	DeletePlaylist(name string) error
	GetPlaylists() ([]db.Playlist, error)
	AddTrackToPlaylist(playlistName string, videoID string) error
	RemoveTrackFromPlaylist(playlistName string, videoID string) error
	GetPlaylistTracks(name string) ([]provider.Track, error)
	PlayPlaylist(name string) error
	PlayTracks(tracks []provider.Track) error
	GetActiveDownloads() map[string]float64
	GetDownloadedTracks() ([]provider.Track, error)
	DeleteDownload(videoID string) error
	ClearCache() error
	GetConfig() *config.Config
	SaveConfig() error
	GetCacheSize() int64
	SetRecommendationMode(mode string)
	GetRecommendationReason(videoID string) string
	GetTrackStats(videoID string) (*db.TrackStats, error)

	// Listener feedback for the recommender.
	StartRadio(track provider.Track) error
	SetTrackBias(videoID string, delta int)
	TrackBias(videoID string) int
	AvoidArtist(artist string)
	AllowArtist(artist string)
	IsArtistAvoided(artist string) bool
	GetAudioQuality() (label string, lowCache bool)

	// PollStatus returns the most recent transient status event (e.g. a
	// playback failure) if one has occurred since the last poll.
	PollStatus() (StatusEvent, bool)

	DownloadTrack(track provider.Track)
	DownloadTracks(tracks []provider.Track)

	// Resume position persistence across launches.
	SaveResumePosition(pos time.Duration)
	ResumePosition(videoID string) time.Duration

	// StopAfterCurrent stops playback when the current track finishes.
	SetStopAfterCurrent(stop bool)
	StopAfterCurrent() bool
}

// StatusEvent is a short-lived message destined for the UI status area.
type StatusEvent struct {
	Message string
	IsError bool
}

// DefaultEngine is the production Engine implementation that wires together the
// provider, extractor, player, and database.
type DefaultEngine struct {
	mu sync.RWMutex

	cfg         *config.Config
	provider    provider.Provider
	recommender Recommender
	extractor   extractor.Extractor
	player      player.AudioPlayer
	mpris       *mpris.Manager
	db          *db.DB

	preloadID     string
	preloadURL    string
	preloadACodec string
	preloadABR    float64
	isPreloading  bool

	queue             []provider.Track
	currentTrack      *provider.Track
	stopAfterCurrent  bool
	currentStreamURL  string
	currentACodec     string
	currentABR        float64
	currentLowCache   bool
	currentTrackStart time.Time
	currentTrackDone  bool
	currentLyrics     string
	lyricsBrowseID    string
	cancel            context.CancelFunc
	retryCount        int

	downloads   map[string]float64
	downloadSem chan struct{}

	httpClient *http.Client

	consecutiveProviderFails int
	circuitOpenUntil         time.Time

	statusMsg     string
	statusIsError bool
}

// New creates a new DefaultEngine with the given dependencies and restores
// persisted queue and playback state.
func New(cfg *config.Config, prov provider.Provider, ext extractor.Extractor, pl player.AudioPlayer, database *db.DB) *DefaultEngine {
	e := &DefaultEngine{
		cfg:         cfg,
		provider:    prov,
		recommender: newProviderRecommender(database, prov, cfg.ScoringWeights),
		extractor:   ext,
		player:      pl,
		db:          database,
		downloads:   make(map[string]float64),
		downloadSem: make(chan struct{}, 2),
		httpClient:  &http.Client{Timeout: 3 * time.Second},
	}
	e.loadQueue()
	e.loadState()
	return e
}

func (e *DefaultEngine) setStatus(msg string, isError bool) {
	e.mu.Lock()
	e.statusMsg = msg
	e.statusIsError = isError
	e.mu.Unlock()
}

// PollStatus returns the most recent transient status event (e.g. a
// playback failure) if one has occurred since the last poll.
func (e *DefaultEngine) PollStatus() (StatusEvent, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.statusMsg == "" {
		return StatusEvent{}, false
	}
	ev := StatusEvent{Message: e.statusMsg, IsError: e.statusIsError}
	e.statusMsg = ""
	return ev, true
}
