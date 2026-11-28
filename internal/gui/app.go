package gui

import (
	"context"
	"fmt"
	"strings"
	"time"

	mygo "github.com/egoist/mygo"
	ui "github.com/egoist/mygo/ui"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/engine"
	"github.com/Kush-Singh-26/goktave/internal/lrc"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
	"github.com/Kush-Singh-26/goktave/internal/scrobble"
)

type Page int

const (
	PageResults Page = iota
	PageNowPlaying
	PageQueue
	PagePlaylists
	PageLiked
	PageHistory
	PageDownloads
	PageSettings
)

// biasStepGUI matches engine.biasStep: one click of More/Less like.
const biasStepGUI = 50

type App struct {
	eng engine.Engine
	win *mygo.Window
	art *artCache

	page   Page
	pageID string
	sideID string

	query        string
	suggestions  []string
	searching    bool
	searchSeq    int
	suggestSeq   int
	searchCancel context.CancelFunc

	results         []provider.Track
	playlistTracks  []provider.Track
	playlists       []db.Playlist
	liked           []provider.Track
	likedSet        map[string]bool
	history         []provider.Track
	searchHistory   []string
	downloads       []provider.Track
	queue           []provider.Track
	activeDownloads map[string]float64

	searchHandle ui.Handle

	resultList         ui.ListState
	queueList          ui.ListState
	playlistList       ui.ListState
	playlistTracksList ui.ListState
	likedList          ui.ListState
	historyList        ui.ListState
	downloadList       ui.ListState
	lyricList          ui.ListState

	current            *provider.Track
	currentID          string
	playerMarqueeStart time.Time
	currentStats       *db.TrackStats
	position           time.Duration
	state              player.State
	volume             float64
	seekPos            float64
	seeking            bool
	bars               []float64
	lastProgress       time.Time
	hadDownloads       bool

	lyricsRaw     string
	lyrics        []lrc.Line
	lyricsOffset  time.Duration
	activeLyric   int
	scrolledLyric int

	sleepUntil     time.Time
	lastResumeSave time.Time

	theme          *ui.Theme
	themeName      string
	accent         string
	albumColor     bool
	albumAccent    string
	albumAccentFor string
	vizMode        int
	recMode        string
	lbEnabled      bool
	lbToken        string
	cacheLimit     float64
	cacheSize      int64
	spectrum       []ui.Color

	newPlaylist     string
	showNewPlaylist bool
	deleteTarget    string
	showDelete      bool
	showClear       bool
	toasts          []toastMsg

	testMode bool
	postFn   func(func())
}

type toastMsg struct {
	text string
	err  bool
}

func New(eng engine.Engine) *App {
	cfg := eng.GetConfig()
	a := &App{
		eng:             eng,
		page:            PageResults,
		sideID:          "search",
		likedSet:        make(map[string]bool),
		activeDownloads: make(map[string]float64),
		themeName:       cfg.Theme,
		accent:          cfg.AccentOverride,
		albumColor:      cfg.AlbumColorAccent,
		vizMode:         cfg.VizMode,
		recMode:         cfg.RecommendationMode,
		lbEnabled:       cfg.ListenBrainzEnabled,
		lbToken:         cfg.ListenBrainzToken,
		cacheLimit:      cfg.MaxCacheSizeGB,
		lyricsOffset:    time.Duration(cfg.LyricsOffsetMS) * time.Millisecond,
		activeLyric:     -1,
		scrolledLyric:   -1,
	}
	a.art = newArtCache(func(fn func()) { a.post(fn) })
	a.applyTheme()
	return a
}

func (a *App) Start() {
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Goktave",
		Width:     1180,
		Height:    760,
		MinWidth:  860,
		MinHeight: 560,
		StateKey:  "main",
		Content:   ui.View(a.view),
	})
	a.win.OnClosed(func() { mygo.App.Quit() })
	a.win.SetFullScreen(false)
	_ = a.win.SetIcon(appIconPNG)
	a.applyTheme()
	a.refreshLibrary()
	a.queue = a.eng.GetQueue()
}

func (a *App) post(fn func()) {
	if a.postFn != nil {
		a.postFn(fn)
		return
	}
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}

func (a *App) applyTheme() {
	accent := a.accent
	if a.albumColor && a.albumAccent != "" {
		accent = a.albumAccent
	}
	a.theme = buildTheme(a.themeName, accent)
	a.setSpectrum()
}

func (a *App) setSpectrum() {
	t := spectrumOf(a.themeName)
	a.spectrum = make([]ui.Color, len(t))
	for i, h := range t {
		a.spectrum[i] = ui.Hex(h)
	}
}

func (a *App) refreshLibrary() {
	go func() {
		playlists, _ := a.eng.GetPlaylists()
		liked, _ := a.eng.GetLikedTracks()
		history, _ := a.eng.GetHistory(100)
		searchHistory, _ := a.eng.GetSearchHistory(10)
		downloads, _ := a.eng.GetDownloadedTracks()
		size := a.eng.GetCacheSize()
		a.post(func() {
			a.playlists = playlists
			a.liked = liked
			a.likedSet = make(map[string]bool, len(liked))
			for _, t := range liked {
				a.likedSet[t.VideoID] = true
			}
			a.history = history
			a.searchHistory = searchHistory
			a.downloads = downloads
			a.cacheSize = size
		})
	}()
}

func (a *App) refreshLiked() {
	go func() {
		liked, _ := a.eng.GetLikedTracks()
		a.post(func() {
			a.liked = liked
			a.likedSet = make(map[string]bool, len(liked))
			for _, t := range liked {
				a.likedSet[t.VideoID] = true
			}
		})
	}()
}

func (a *App) refreshDownloads() {
	go func() {
		downloads, _ := a.eng.GetDownloadedTracks()
		size := a.eng.GetCacheSize()
		a.post(func() {
			a.downloads = downloads
			a.cacheSize = size
		})
	}()
}

func (a *App) refreshPlaylistTracks(name string) {
	if name == "" {
		return
	}
	go func() {
		tracks, err := a.eng.GetPlaylistTracks(name)
		if err != nil {
			return
		}
		a.post(func() {
			if a.pageID == name {
				a.playlistTracks = tracks
			}
		})
	}()
}

func (a *App) setSide(id string) {
	a.sideID = id
	switch id {
	case "search":
		a.page = PageResults
	case "now":
		a.page = PageNowPlaying
	case "queue":
		a.page = PageQueue
		a.queue = a.eng.GetQueue()
	case "playlists":
		a.page = PagePlaylists
		if a.pageID == "" && len(a.playlists) > 0 {
			a.pageID = a.playlists[0].Name
		}
		a.refreshPlaylistTracks(a.pageID)
	case "liked":
		a.page = PageLiked
		a.refreshLiked()
	case "history":
		a.page = PageHistory
		a.refreshLibrary()
	case "downloads":
		a.page = PageDownloads
		a.refreshDownloads()
	case "settings":
		a.page = PageSettings
	}
}

func (a *App) doSearch() {
	q := strings.TrimSpace(a.query)
	if q == "" {
		return
	}
	if a.searchCancel != nil {
		a.searchCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.searchCancel = cancel
	a.searchSeq++
	seq := a.searchSeq
	a.searching = true
	a.suggestions = nil
	a.page = PageResults
	a.sideID = "search"
	a.searchHistory = prependQuery(a.searchHistory, q)

	go func() {
		tracks, err := a.eng.Search(ctx, q)
		a.post(func() {
			if seq != a.searchSeq {
				return
			}
			a.searching = false
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			a.results = tracks
		})
	}()
}

func (a *App) scheduleSuggest() {
	q := strings.TrimSpace(a.query)
	if q == "" {
		a.suggestions = nil
		return
	}
	a.suggestSeq++
	seq := a.suggestSeq
	go func() {
		time.Sleep(250 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		s, err := a.eng.GetSuggestions(ctx, q)
		if err != nil {
			return
		}
		a.post(func() {
			if seq == a.suggestSeq {
				a.suggestions = s
			}
		})
	}()
}

func (a *App) play(t provider.Track) {
	a.flash("Loading "+t.Title+"…", false)
	go func() {
		err := a.eng.Play(t)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
			}
		})
	}()
}

func (a *App) queueTrack(t provider.Track) {
	a.eng.Queue(t)
	a.queue = a.eng.GetQueue()
	a.flash("Queued "+t.Title, false)
}

func (a *App) playNext() {
	go func() {
		if err := a.eng.Next(); err != nil {
			a.post(func() { a.flash(err.Error(), true) })
		}
	}()
}

func (a *App) playPrev() {
	go func() {
		if err := a.eng.Prev(); err != nil {
			a.post(func() { a.flash(err.Error(), true) })
		}
	}()
}

func (a *App) togglePause() {
	// Pausing is the natural point to remember where the listener was.
	if a.state == player.StatePlaying && a.position > 0 {
		pos := a.position
		go a.eng.SaveResumePosition(pos)
	}
	go a.eng.TogglePause()
}

// testListenBrainz validates the pasted token and reports the user name.
func (a *App) testListenBrainz() {
	token := strings.TrimSpace(a.lbToken)
	if token == "" {
		a.flash("Paste a ListenBrainz token first", true)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		client := &scrobble.ListenBrainz{Token: token}
		user, err := client.ValidateToken(ctx)
		a.post(func() {
			if err != nil {
				a.flash("ListenBrainz: "+err.Error(), true)
				return
			}
			a.flash("ListenBrainz connected as "+user, false)
		})
	}()
}

// startRadio clears the queue and refills it from the track's radio.
func (a *App) startRadio(t provider.Track) {
	a.flash("Starting radio for "+t.Title+"…", false)
	go func() {
		err := a.eng.StartRadio(t)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
			}
			a.queue = a.eng.GetQueue()
		})
	}()
}

// biasTrack records a More/Less like click for future radio queues.
func (a *App) biasTrack(t provider.Track, delta int) {
	a.eng.SetTrackBias(t.VideoID, delta)
	if delta > 0 {
		a.flash("More like this", false)
	} else {
		a.flash("Less like this", false)
	}
}

// toggleArtistAvoid excludes or readmits an artist in radio queues.
func (a *App) toggleArtistAvoid(artist string) {
	if artist == "" {
		return
	}
	if a.eng.IsArtistAvoided(artist) {
		a.eng.AllowArtist(artist)
		a.flash("Allowing "+artist, false)
		return
	}
	a.eng.AvoidArtist(artist)
	a.flash("Avoiding "+artist, false)
}

// downloadAll queues every track for offline caching.
func (a *App) downloadAll(tracks []provider.Track) {
	if len(tracks) == 0 {
		return
	}
	a.eng.DownloadTracks(tracks)
	a.flash(fmt.Sprintf("Downloading %d tracks", len(tracks)), false)
	a.refreshDownloads()
}

// playAll replaces the queue with tracks and starts the first one.
func (a *App) playAll(tracks []provider.Track) {
	if len(tracks) == 0 {
		return
	}
	go func() {
		err := a.eng.PlayTracks(tracks)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			a.queue = a.eng.GetQueue()
		})
	}()
}

// setSleep starts a sleep timer that stops playback after d, or cancels it
// when d is not positive.
func (a *App) setSleep(d time.Duration) {
	if d <= 0 {
		a.sleepUntil = time.Time{}
		a.flash("Sleep timer off", false)
		return
	}
	a.sleepUntil = time.Now().Add(d)
	a.flash("Sleeping in "+fmtDuration(int(d.Seconds())), false)
}

// adjustLyricsOffset nudges the lyric highlight against the audio clock.
func (a *App) adjustLyricsOffset(d time.Duration) {
	a.lyricsOffset += d
	if a.lyricsOffset > 5*time.Second {
		a.lyricsOffset = 5 * time.Second
	}
	if a.lyricsOffset < -5*time.Second {
		a.lyricsOffset = -5 * time.Second
	}
	a.saveSettings()
}

func (a *App) seek(to time.Duration) {
	go func() {
		if err := a.eng.Seek(to); err != nil {
			a.post(func() { a.flash(err.Error(), true) })
		}
	}()
}

func (a *App) seekBy(delta time.Duration) {
	to := a.position + delta
	if to < 0 {
		to = 0
	}
	if a.current != nil && a.current.Duration > 0 {
		max := time.Duration(a.current.Duration) * time.Second
		if to > max {
			to = max
		}
	}
	a.seek(to)
}

func (a *App) toggleLike(t provider.Track) {
	go func() {
		ok, err := a.eng.ToggleLike(t.VideoID)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			if ok {
				a.likedSet[t.VideoID] = true
				a.flash("Liked "+t.Title, false)
			} else {
				delete(a.likedSet, t.VideoID)
				a.flash("Removed like", false)
			}
			a.refreshLiked()
		})
	}()
}

func (a *App) download(t provider.Track) {
	a.eng.DownloadTrack(t)
	a.flash("Downloading "+t.Title, false)
	a.refreshDownloads()
}

func (a *App) deleteDownload(t provider.Track) {
	go func() {
		err := a.eng.DeleteDownload(t.VideoID)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
			}
			a.refreshDownloads()
		})
	}()
}

func (a *App) addToPlaylist(name, videoID string) {
	go func() {
		err := a.eng.AddTrackToPlaylist(name, videoID)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			a.flash("Added to "+name, false)
			a.refreshPlaylistTracks(name)
		})
	}()
}

func (a *App) removeFromPlaylist(name, videoID string) {
	go func() {
		err := a.eng.RemoveTrackFromPlaylist(name, videoID)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			a.refreshPlaylistTracks(name)
		})
	}()
}

func (a *App) createPlaylist() {
	name := strings.TrimSpace(a.newPlaylist)
	if name == "" {
		return
	}
	a.showNewPlaylist = false
	a.newPlaylist = ""
	go func() {
		err := a.eng.CreatePlaylist(name)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
				return
			}
			a.pageID = name
			a.refreshLibrary()
			a.refreshPlaylistTracks(name)
		})
	}()
}

func (a *App) deletePlaylist(name string) {
	go func() {
		err := a.eng.DeletePlaylist(name)
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
			}
			if a.pageID == name {
				a.pageID = ""
				a.playlistTracks = nil
			}
			a.refreshLibrary()
		})
	}()
}

func (a *App) clearCache() {
	go func() {
		err := a.eng.ClearCache()
		a.post(func() {
			if err != nil {
				a.flash(err.Error(), true)
			} else {
				a.flash("Cache cleared", false)
			}
			a.refreshDownloads()
		})
	}()
}

func (a *App) saveSettings() {
	cfg := a.eng.GetConfig()
	cfg.Theme = a.themeName
	cfg.AccentOverride = a.accent
	cfg.AlbumColorAccent = a.albumColor
	cfg.VizMode = a.vizMode
	cfg.RecommendationMode = a.recMode
	cfg.ListenBrainzEnabled = a.lbEnabled
	cfg.ListenBrainzToken = strings.TrimSpace(a.lbToken)
	cfg.MaxCacheSizeGB = a.cacheLimit
	cfg.LyricsOffsetMS = int(a.lyricsOffset / time.Millisecond)
	a.applyTheme()
	a.eng.SaveConfig()
}

func (a *App) flash(msg string, isErr bool) {
	a.toasts = append(a.toasts, toastMsg{text: msg, err: isErr})
}

func prependQuery(list []string, q string) []string {
	out := []string{q}
	for _, s := range list {
		if s == q {
			continue
		}
		out = append(out, s)
		if len(out) == 10 {
			break
		}
	}
	return out
}
