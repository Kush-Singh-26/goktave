package engine

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/extractor"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type fakeRecommendationProvider struct {
	tracks   []provider.Track
	browseID string
	err      error
	called   chan struct{}
	release  chan struct{}
}

func (p *fakeRecommendationProvider) Search(ctx context.Context, query string) ([]provider.Track, error) {
	return nil, nil
}

func (p *fakeRecommendationProvider) GetSuggestions(ctx context.Context, input string) ([]string, error) {
	return nil, nil
}

func (p *fakeRecommendationProvider) GetUpNext(ctx context.Context, videoID string) ([]provider.Track, string, error) {
	if p.called != nil {
		close(p.called)
	}
	if p.release != nil {
		<-p.release
	}
	return p.tracks, p.browseID, p.err
}

func (p *fakeRecommendationProvider) GetLyrics(ctx context.Context, browseID string) (string, error) {
	return "", nil
}

type fakeExtractor struct{}

func (f *fakeExtractor) Extract(_ context.Context, _ string) (*extractor.StreamInfo, error) {
	return &extractor.StreamInfo{URL: "http://fake/stream"}, nil
}

func (f *fakeExtractor) Invalidate(_ string) {}

type fakePlayer struct {
	state       player.State
	volume      float64
	paused      bool
	lastPos     time.Duration
	pos         time.Duration
	offsets     chan time.Duration
	waitRelease chan struct{}
	waitDone    chan struct{}
}

func (f *fakePlayer) Play(_ string) error {
	f.state = player.StatePlaying
	f.paused = false
	return nil
}
func (f *fakePlayer) PlayWithOffset(_ string, offset time.Duration) error {
	f.state = player.StatePlaying
	f.paused = false
	if f.offsets != nil {
		f.offsets <- offset
	}
	return nil
}
func (f *fakePlayer) Stop()                       { f.state = player.StateStopped; f.paused = false }
func (f *fakePlayer) Pause()                      { f.paused = true }
func (f *fakePlayer) Resume()                     { f.paused = false }
func (f *fakePlayer) TogglePause() bool           { f.paused = !f.paused; return f.paused }
func (f *fakePlayer) SetVolume(v float64)         { f.volume = v }
func (f *fakePlayer) GetVolume() float64          { return f.volume }
func (f *fakePlayer) State() player.State         { return f.state }
func (f *fakePlayer) Position() time.Duration     { return f.pos }
func (f *fakePlayer) LastPosition() time.Duration { return f.lastPos }
func (f *fakePlayer) Wait() error {
	if f.waitRelease != nil {
		if f.waitDone != nil {
			defer close(f.waitDone)
		}
		<-f.waitRelease
	}
	return nil
}
func (f *fakePlayer) GetVisualizerBars(_ int) []float64 { return nil }

func TestNextIgnoresStaleRecommendationResponse(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{
		tracks: []provider.Track{
			{VideoID: "seed", Title: "Seed"},
			{VideoID: "next", Title: "Next"},
		},
		called:  make(chan struct{}),
		release: make(chan struct{}),
	}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := New(newTestConfig(t), prov, ext, pl, database)
	engine.currentTrack = &provider.Track{VideoID: "seed", Title: "Seed"}

	done := make(chan error, 1)
	go func() {
		done <- engine.Next()
	}()

	select {
	case <-prov.called:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for recommendation fetch")
	}

	engine.mu.Lock()
	engine.currentTrack = &provider.Track{VideoID: "other", Title: "Other"}
	engine.mu.Unlock()
	close(prov.release)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Next returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for Next to return")
	}

	if queue := engine.GetQueue(); len(queue) != 0 {
		t.Fatalf("expected stale recommendations to be ignored, got queue %#v", queue)
	}
}

func TestRecommenderRanksAndFiltersCandidates(t *testing.T) {
	database := newTestDB(t)
	liked := provider.Track{VideoID: "liked", Title: "Liked", Artist: "Artist A"}
	if err := database.SaveTrack(liked); err != nil {
		t.Fatal(err)
	}
	if likedNow, err := database.ToggleLike(liked.VideoID); err != nil || !likedNow {
		t.Fatalf("ToggleLike() = %v, %v; want liked", likedNow, err)
	}
	if err := database.AddPlaybackEvent(db.PlaybackEvent{
		VideoID:         "recent",
		EndedAt:         950,
		PlayedSeconds:   30,
		DurationSeconds: 180,
		CompletionRatio: 0.17,
		EndReason:       db.PlaybackEndManualSkip,
	}); err != nil {
		t.Fatal(err)
	}

	r := newProviderRecommender(database, &fakeRecommendationProvider{}, config.DefaultScoringWeights())
	r.now = func() time.Time {
		return time.Unix(1000, 0)
	}

	ranked := r.RankCandidates(
		provider.Track{VideoID: "seed", Title: "Seed", Artist: "Seed Artist"},
		[]provider.Track{
			{VideoID: "seed", Title: "Seed"},
			{VideoID: "queued", Title: "Queued"},
			{VideoID: "recent", Title: "Recent"},
			{VideoID: "liked", Title: "Liked", Artist: "Artist A"},
			{VideoID: "plain", Title: "Plain"},
			{VideoID: "liked", Title: "Liked Duplicate", Artist: "Artist A"},
		},
		[]provider.Track{{VideoID: "queued", Title: "Queued"}},
		10,
	)

	gotIDs := make([]string, 0, len(ranked))
	for _, track := range ranked {
		gotIDs = append(gotIDs, track.VideoID)
	}
	wantIDs := []string{"liked", "plain", "recent"}
	if len(gotIDs) != len(wantIDs) {
		t.Fatalf("ranked IDs = %v, want %v", gotIDs, wantIDs)
	}
	for index := range wantIDs {
		if gotIDs[index] != wantIDs[index] {
			t.Fatalf("ranked IDs = %v, want %v", gotIDs, wantIDs)
		}
	}
}

func TestRecommenderUsesPlaybackStats(t *testing.T) {
	database := newTestDB(t)
	if err := database.AddPlaybackEvent(db.PlaybackEvent{
		ID:              "completed",
		VideoID:         "completed",
		EndedAt:         1000,
		PlayedSeconds:   180,
		DurationSeconds: 180,
		CompletionRatio: 1,
		EndReason:       db.PlaybackEndCompleted,
	}); err != nil {
		t.Fatal(err)
	}
	if err := database.AddPlaybackEvent(db.PlaybackEvent{
		ID:              "skipped",
		VideoID:         "skipped",
		EndedAt:         199000,
		PlayedSeconds:   5,
		DurationSeconds: 180,
		CompletionRatio: 0.03,
		EndReason:       db.PlaybackEndManualSkip,
	}); err != nil {
		t.Fatal(err)
	}

	r := newProviderRecommender(database, &fakeRecommendationProvider{}, config.DefaultScoringWeights())
	r.now = func() time.Time {
		return time.Unix(200000, 0)
	}

	ranked := r.RankCandidates(
		provider.Track{VideoID: "seed", Title: "Seed"},
		[]provider.Track{
			{VideoID: "skipped", Title: "Skipped"},
			{VideoID: "completed", Title: "Completed"},
			{VideoID: "plain", Title: "Plain"},
		},
		nil,
		10,
	)

	gotIDs := make([]string, 0, len(ranked))
	for _, track := range ranked {
		gotIDs = append(gotIDs, track.VideoID)
	}
	wantIDs := []string{"completed", "plain", "skipped"}
	if len(gotIDs) != len(wantIDs) {
		t.Fatalf("ranked IDs = %v, want %v", gotIDs, wantIDs)
	}
	for index := range wantIDs {
		if gotIDs[index] != wantIDs[index] {
			t.Fatalf("ranked IDs = %v, want %v", gotIDs, wantIDs)
		}
	}
}

func TestRecommenderPropagatesProviderError(t *testing.T) {
	database := newTestDB(t)
	wantErr := errors.New("provider failed")
	r := newProviderRecommender(database, &fakeRecommendationProvider{err: wantErr}, config.DefaultScoringWeights())

	tracks, err := r.NextTracks(t.Context(), provider.Track{VideoID: "seed"}, nil, 20)
	if !errors.Is(err, wantErr) {
		t.Fatalf("NextTracks error = %v, want %v", err, wantErr)
	}
	if tracks != nil {
		t.Fatalf("NextTracks tracks = %#v, want nil", tracks)
	}
}

func TestNextAutoFillsQueueFromRecommender(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{
		tracks: []provider.Track{
			{VideoID: "rec1", Title: "Rec 1"},
			{VideoID: "rec2", Title: "Rec 2"},
		},
	}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := New(newTestConfig(t), prov, ext, pl, database)
	engine.currentTrack = &provider.Track{VideoID: "current", Title: "Current"}

	if err := engine.Next(); err != nil {
		t.Fatalf("Next returned error: %v", err)
	}

	queue := engine.GetQueue()
	if len(queue) != 1 {
		t.Fatalf("queue length = %d, want 1 (remaining after one was played)", len(queue))
	}
	if queue[0].VideoID != "rec2" {
		t.Fatalf("queue[0].VideoID = %q, want rec2", queue[0].VideoID)
	}
	if engine.GetCurrentTrack().VideoID != "rec1" {
		t.Fatalf("current track = %q, want rec1", engine.GetCurrentTrack().VideoID)
	}
}

func TestNextGracefullyHandlesProviderFailure(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{err: errors.New("network error")}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := New(newTestConfig(t), prov, ext, pl, database)
	engine.currentTrack = &provider.Track{VideoID: "current", Title: "Current"}

	if err := engine.Next(); err != nil {
		t.Fatalf("Next returned error: %v", err)
	}

	if queue := engine.GetQueue(); len(queue) != 0 {
		t.Fatalf("expected empty queue after provider failure, got %v", queue)
	}
	if engine.GetCurrentTrack().VideoID != "current" {
		t.Fatalf("current track changed after provider failure")
	}
}

func TestNextReturnsNilWhenNoTrackPlaying(t *testing.T) {
	database := newTestDB(t)
	prov := &fakeRecommendationProvider{}
	ext := &fakeExtractor{}
	pl := &fakePlayer{}
	engine := New(newTestConfig(t), prov, ext, pl, database)

	if err := engine.Next(); err != nil {
		t.Fatalf("Next returned error: %v", err)
	}
}

func TestRecommenderPenalizesArtistStreak(t *testing.T) {
	database := newTestDB(t)
	r := newProviderRecommender(database, &fakeRecommendationProvider{}, config.DefaultScoringWeights())
	r.now = func() time.Time {
		return time.Unix(1000, 0)
	}

	ranked := r.RankCandidates(
		provider.Track{VideoID: "seed", Title: "Seed", Artist: "Streak Artist"},
		[]provider.Track{
			{VideoID: "a1", Title: "A1", Artist: "Streak Artist"},
			{VideoID: "b1", Title: "B1", Artist: "Other Artist"},
		},
		[]provider.Track{
			{VideoID: "q1", Title: "Q1", Artist: "Streak Artist"},
		},
		10,
	)

	if len(ranked) != 2 {
		t.Fatalf("ranked length = %d, want 2", len(ranked))
	}
	// b1 should rank higher because a1 gets the artist streak penalty
	// (Streak Artist appears in seed + queue already = 2 occurrences).
	if ranked[0].VideoID != "b1" {
		t.Fatalf("ranked[0].VideoID = %q, want b1 (non-streak artist should rank higher)", ranked[0].VideoID)
	}
}

func TestSmartShuffleAvoidsSameArtistBackToBack(t *testing.T) {
	tracks := []provider.Track{
		{VideoID: "1", Title: "T1", Artist: "Artist A"},
		{VideoID: "2", Title: "T2", Artist: "Artist A"},
		{VideoID: "3", Title: "T3", Artist: "Artist B"},
		{VideoID: "4", Title: "T4", Artist: "Artist B"},
		{VideoID: "5", Title: "T5", Artist: "Artist C"},
		{VideoID: "6", Title: "T6", Artist: "Artist C"},
	}

	// Run smart shuffle many times and check that same-artist back-to-back is rare.
	sameArtistCount := 0
	runs := 100
	for range runs {
		shuffled := smartShuffleTracks(tracks)
		for i := 1; i < len(shuffled); i++ {
			if shuffled[i].Artist == shuffled[i-1].Artist {
				sameArtistCount++
			}
		}
	}

	// Pure random would give ~33% same-artist pairs. Smart shuffle should be well under that.
	ratio := float64(sameArtistCount) / float64(runs*len(tracks)-1)
	if ratio > 0.20 {
		t.Fatalf("same-artist back-to-back ratio = %.2f, want < 0.20", ratio)
	}
}

func newTestDB(t *testing.T) *db.DB {
	t.Helper()
	database, err := db.New(filepath.Join(t.TempDir(), "goktave.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	return database
}

func newTestConfig(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	return &config.Config{
		ConfigDir:               dir,
		QueuePath:               filepath.Join(dir, "queue.json"),
		DBPath:                  filepath.Join(dir, "goktave.db"),
		AudioCacheDir:           filepath.Join(dir, "audio"),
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
