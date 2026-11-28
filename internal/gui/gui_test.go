package gui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
	"testing"
	"time"

	ui "github.com/egoist/mygo/ui"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/engine"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type fakeEngine struct {
	engine.Engine
	cfg     *config.Config
	tracks  []provider.Track
	results []provider.Track
}

func (f *fakeEngine) GetConfig() *config.Config { return f.cfg }
func (f *fakeEngine) SaveConfig() error         { return nil }
func (f *fakeEngine) Search(context.Context, string) ([]provider.Track, error) {
	return f.results, nil
}
func (f *fakeEngine) GetSuggestions(context.Context, string) ([]string, error) {
	return nil, nil
}
func (f *fakeEngine) PollStatus() (engine.StatusEvent, bool) {
	return engine.StatusEvent{}, false
}
func (f *fakeEngine) GetPlayPosition() time.Duration { return 0 }
func (f *fakeEngine) GetState() player.State         { return player.StateStopped }
func (f *fakeEngine) GetVolume() float64             { return 1 }
func (f *fakeEngine) GetVisualizerBars(int) []float64 {
	return nil
}
func (f *fakeEngine) GetCurrentTrack() *provider.Track { return nil }
func (f *fakeEngine) GetQueue() []provider.Track       { return nil }
func (f *fakeEngine) GetLyrics() string                { return "" }
func (f *fakeEngine) GetActiveDownloads() map[string]float64 {
	return nil
}
func (f *fakeEngine) GetAudioQuality() (string, bool)  { return "", false }
func (f *fakeEngine) SaveResumePosition(time.Duration) {}
func (f *fakeEngine) ResumePosition(string) time.Duration {
	return 0
}
func (f *fakeEngine) SetStopAfterCurrent(bool)        {}
func (f *fakeEngine) DownloadTracks([]provider.Track) {}
func (f *fakeEngine) StopAfterCurrent() bool          { return false }
func (f *fakeEngine) GetRecommendationReason(string) string {
	return ""
}
func (f *fakeEngine) GetTrackStats(string) (*db.TrackStats, error) {
	return nil, fmt.Errorf("no stats")
}
func (f *fakeEngine) StartRadio(provider.Track) error { return nil }
func (f *fakeEngine) SetTrackBias(string, int)        {}
func (f *fakeEngine) TrackBias(string) int            { return 0 }
func (f *fakeEngine) AvoidArtist(string)              {}
func (f *fakeEngine) AllowArtist(string)              {}
func (f *fakeEngine) IsArtistAvoided(string) bool     { return false }

func TestViewShowsResults(t *testing.T) {
	eng := &fakeEngine{cfg: config.Default()}
	app := New(eng)
	app.testMode = true
	app.results = []provider.Track{{
		VideoID:  "abc",
		Title:    "Hello Song",
		Artist:   "The Artist",
		Duration: 65,
	}}

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	if !tester.HasText("Hello Song") {
		t.Fatal("results view does not show the track title")
	}
	if !tester.HasText("The Artist") {
		t.Fatal("results view does not show the artist")
	}
	if !tester.HasText("Search") {
		t.Fatal("window does not show the search navigation")
	}
	if !tester.HasText("Goktave") {
		t.Fatal("sidebar does not show the app logo wordmark")
	}
}

func TestSearchShowsResults(t *testing.T) {
	eng := &fakeEngine{
		cfg:     config.Default(),
		results: []provider.Track{{VideoID: "xyz", Title: "Found Song", Artist: "Singer", Duration: 120}},
	}
	app := New(eng)
	app.testMode = true

	posted := make(chan struct{}, 1)
	app.postFn = func(fn func()) {
		fn()
		select {
		case posted <- struct{}{}:
		default:
		}
	}

	app.query = "found"
	app.doSearch()
	select {
	case <-posted:
	case <-time.After(2 * time.Second):
		t.Fatal("search did not publish results")
	}

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()
	if !tester.HasText("Found Song") {
		t.Fatal("search result is not shown")
	}
}

func TestSeekSliderSeeksOnceOnRelease(t *testing.T) {
	eng := &seekEngine{
		fakeEngine: fakeEngine{cfg: config.Default()},
		track:      provider.Track{VideoID: "seek", Title: "Seek Me", Duration: 200},
		seeks:      make(chan time.Duration, 4),
	}
	app := New(eng)
	app.testMode = true
	app.current = &eng.track
	app.position = 30 * time.Second

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	info, ok := tester.AccessByRole(ui.RoleSlider, "Seek")
	if !ok {
		t.Fatal("seek slider not found")
	}
	b := info.Bounds
	x, y := b.X+b.W*0.75, b.Y+b.H/2

	tester.Press(x, y)
	tester.Frame()
	if app.seekPos < 100 {
		t.Fatalf("knob snapped back to %v while held, want the dragged position", app.seekPos)
	}
	select {
	case off := <-eng.seeks:
		t.Fatalf("seeked %v while the slider was held", off)
	default:
	}

	tester.Release(x, y)
	tester.Frame()
	select {
	case off := <-eng.seeks:
		if off <= 0 || off >= 200*time.Second {
			t.Fatalf("seek offset out of range: %v", off)
		}
	case <-time.After(time.Second):
		t.Fatal("release did not seek")
	}
	select {
	case off := <-eng.seeks:
		t.Fatalf("seeked again after release: %v", off)
	case <-time.After(50 * time.Millisecond):
	}
}

type seekEngine struct {
	fakeEngine
	track provider.Track
	seeks chan time.Duration
}

func (s *seekEngine) GetCurrentTrack() *provider.Track { return &s.track }
func (s *seekEngine) GetState() player.State           { return player.StatePlaying }
func (s *seekEngine) GetPlayPosition() time.Duration   { return 0 }
func (s *seekEngine) Seek(off time.Duration) error {
	s.seeks <- off
	return nil
}

type lyricsEngine struct {
	fakeEngine
	track  provider.Track
	lyrics string
	pos    time.Duration
}

func (l *lyricsEngine) GetCurrentTrack() *provider.Track { return &l.track }
func (l *lyricsEngine) GetQueue() []provider.Track       { return nil }
func (l *lyricsEngine) GetLyrics() string                { return l.lyrics }
func (l *lyricsEngine) GetPlayPosition() time.Duration   { return l.pos }
func (l *lyricsEngine) GetState() player.State           { return player.StatePlaying }

type stoppedEngine struct {
	fakeEngine
	track   provider.Track
	toggled chan struct{}
}

func (s *stoppedEngine) GetCurrentTrack() *provider.Track { return &s.track }
func (s *stoppedEngine) TogglePause() bool {
	s.toggled <- struct{}{}
	return false
}

func TestHistoryAllowsDuplicateTracks(t *testing.T) {
	eng := &fakeEngine{cfg: config.Default()}
	app := New(eng)
	app.testMode = true
	app.page = PageHistory
	track := provider.Track{VideoID: "dup", Title: "Played Twice", Duration: 100}
	app.history = []provider.Track{track, track}

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()
	if !tester.HasText("Played Twice") {
		t.Fatal("duplicate history tracks are not shown")
	}
}

func TestPlayButtonResumesRestoredTrack(t *testing.T) {
	eng := &stoppedEngine{
		fakeEngine: fakeEngine{cfg: config.Default()},
		track:      provider.Track{VideoID: "restored", Title: "Restored", Duration: 200},
		toggled:    make(chan struct{}, 1),
	}
	app := New(eng)
	app.testMode = true
	app.current = &eng.track

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	if err := tester.Click("▶"); err != nil {
		t.Fatalf("play button not found: %v", err)
	}

	select {
	case <-eng.toggled:
	case <-time.After(time.Second):
		t.Fatal("play button did not resume the restored, stopped track")
	}
}

type restoredEngine struct {
	fakeEngine
	track provider.Track
}

func (r *restoredEngine) GetCurrentTrack() *provider.Track { return &r.track }
func (r *restoredEngine) ResumePosition(string) time.Duration {
	return 42 * time.Second
}

func TestRestoredTrackShowsResumePosition(t *testing.T) {
	eng := &restoredEngine{
		fakeEngine: fakeEngine{cfg: config.Default()},
		track:      provider.Track{VideoID: "res", Title: "Resumed", Duration: 200},
	}
	app := New(eng)
	app.testMode = true

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	if app.position != 42*time.Second {
		t.Fatalf("position = %v, want the saved 42s (currentID=%q state=%v)", app.position, app.currentID, app.state)
	}
	if !tester.HasText("0:42") {
		t.Fatal("player bar does not show the resumed position")
	}
}

func TestLyricsListScrolls(t *testing.T) {
	var raw string
	for i := 0; i < 80; i++ {
		raw += fmt.Sprintf("[00:%02d.00]Lyric line %03d\n", i%60, i)
	}
	eng := &lyricsEngine{fakeEngine: fakeEngine{cfg: config.Default()},
		track: provider.Track{VideoID: "lyr", Title: "Lyrics", Duration: 300}, lyrics: raw}
	app := New(eng)
	app.testMode = true
	app.page = PageNowPlaying

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()
	tester.Frame()

	first, last := app.lyricList.Visible()
	if last-first+1 >= len(app.lyrics) {
		t.Fatalf("lyrics list lays out all %d rows, so it cannot scroll", len(app.lyrics))
	}
	row, ok := tester.Find("Lyric line 000")
	if !ok {
		t.Fatal("first lyric line not found")
	}
	tester.Move(row.X+row.W/2, row.Y+row.H/2)
	tester.Frame()
	tester.Wheel(row.X+row.W/2, row.Y+row.H/2, 0, 100)
	tester.Advance(time.Second)
	tester.Frame()

	if got, _ := app.lyricList.Visible(); got <= first {
		t.Fatalf("wheel did not scroll lyrics: first row %d then %d", first, got)
	}
}

type sleepEngine struct {
	fakeEngine
	stopped chan struct{}
}

func (s *sleepEngine) Stop() {
	select {
	case s.stopped <- struct{}{}:
	default:
	}
}

func TestSleepTimerStopsPlayback(t *testing.T) {
	eng := &sleepEngine{
		fakeEngine: fakeEngine{cfg: config.Default()},
		stopped:    make(chan struct{}, 1),
	}
	app := New(eng)
	app.testMode = true
	app.sleepUntil = time.Now().Add(-time.Second)

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	select {
	case <-eng.stopped:
	case <-time.After(time.Second):
		t.Fatal("sleep timer did not stop playback")
	}
	if !app.sleepUntil.IsZero() {
		t.Fatal("sleep timer should clear after firing")
	}
}

func TestLyricsOffsetShiftsHighlight(t *testing.T) {
	raw := "[00:00.00]Zero\n[00:10.00]Ten\n[00:20.00]Twenty\n"
	eng := &lyricsEngine{fakeEngine: fakeEngine{cfg: config.Default()},
		track:  provider.Track{VideoID: "off", Title: "Offset", Duration: 300},
		lyrics: raw, pos: 12 * time.Second}
	app := New(eng)
	app.testMode = true
	app.page = PageNowPlaying

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	if app.activeLyric != 1 {
		t.Fatalf("active lyric = %d, want 1", app.activeLyric)
	}

	app.adjustLyricsOffset(-3 * time.Second)
	tester.Frame()

	if app.activeLyric != 0 {
		t.Fatalf("active lyric after offset = %d, want 0", app.activeLyric)
	}
	if eng.cfg.LyricsOffsetMS != -3000 {
		t.Fatalf("lyrics offset was not persisted: %d", eng.cfg.LyricsOffsetMS)
	}
}

func TestAlbumColorCheckboxPersists(t *testing.T) {
	eng := &fakeEngine{cfg: config.Default()}
	app := New(eng)
	app.testMode = true
	app.page = PageSettings

	tester := ui.NewTester(app.view, 1180, 760)
	tester.Frame()

	if err := tester.Click("Colour accents from the current artwork"); err != nil {
		t.Fatalf("album colour checkbox not found: %v", err)
	}
	tester.Frame()

	if !eng.cfg.AlbumColorAccent {
		t.Fatal("toggling the checkbox did not persist the setting")
	}
}

func TestDominantColorPicksVividRegion(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			c := color.RGBA{200, 200, 200, 255}
			if x < 20 && y < 20 {
				c = color.RGBA{200, 30, 30, 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	hex := dominantColor(buf.Bytes())
	if hex == "" {
		t.Fatal("no accent colour sampled from artwork")
	}
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		t.Fatalf("bad colour %q: %v", hex, err)
	}
	r, g, b := v>>16, v>>8&0xff, v&0xff
	if r <= g || r <= b {
		t.Fatalf("expected a red accent, got %s", hex)
	}
}

func TestEveryPageRenders(t *testing.T) {
	eng := &lyricsEngine{fakeEngine: fakeEngine{cfg: config.Default()},
		track:  provider.Track{VideoID: "p1", Title: "Page Track", Artist: "Artist", Duration: 120},
		lyrics: "[00:00.00]Line\n", pos: time.Second}
	app := New(eng)
	app.testMode = true
	app.current = &eng.track
	app.pageID = "Mix"
	app.results = []provider.Track{eng.track}
	app.queue = []provider.Track{eng.track}
	app.playlists = []db.Playlist{{Name: "Mix", TrackIDs: []string{"p1"}}}
	app.playlistTracks = []provider.Track{eng.track}
	app.liked = []provider.Track{eng.track}
	app.history = []provider.Track{eng.track}
	app.downloads = []provider.Track{eng.track}

	tester := ui.NewTester(app.view, 1180, 760)
	for _, page := range []Page{
		PageResults, PageNowPlaying, PageQueue, PagePlaylists,
		PageLiked, PageHistory, PageDownloads, PageSettings,
	} {
		app.page = page
		tester.Frame()
	}
}

func TestThemeMapping(t *testing.T) {
	th := buildTheme("Catppuccin Mocha", "")
	if th.Accent == th.Background {
		t.Fatal("theme accent and background should differ")
	}
	if themeIndexByName("missing") != 0 {
		t.Fatal("unknown theme should fall back to the first theme")
	}
	if accentLabel("") != "Theme default" {
		t.Fatal("empty accent should read as the theme default")
	}
}
