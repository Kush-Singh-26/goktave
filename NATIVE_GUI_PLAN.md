# Goktave Native GUI — Implementation Plan

## Status

Implemented and building: shared `internal/backend` bootstrap, shared
`internal/lrc` parser, `cmd/goktave-gui`, and `internal/gui` (theme mapping,
artwork cache, sidebar, search + suggestions, results, player bar, queue,
playlists, liked, history, downloads, now playing + synced lyrics, settings,
visualizer, dialogs, keyboard shortcuts). Verified with `go build ./...`,
`go test ./...`, and a manual Wayland smoke run.

The implementation is intentionally smaller than the file table below:
`internal/gui` is four files (`app.go`, `view.go`, `art.go`, `theme.go`) plus
tests, rather than one file per widget.

## Goal

Add a native desktop GUI to goktave using [MyGo](https://github.com/egoist/mygo)'s
native `ui` package (no WebView), reusing the existing TUI backend unchanged:
`internal/engine`, `provider`, `extractor`, `player` (oto + ffmpeg), `db`,
`mpris`, `config`, and `logger`.

The TUI (`cmd/goktave`) stays. The native app is a separate binary:

```sh
go run ./cmd/goktave-gui
go build -o goktave-gui ./cmd/goktave-gui
```

Reference app: `github.com/egoist/mygo-music` (native UI structure, sidebar +
content + player bar, artwork cache, list/row idioms).

## Decisions

- **Separate binary**: new `cmd/goktave-gui`, existing TUI untouched in behavior.
- **Full feature parity in phases**: search, playback, queue, playlists, liked,
  history, downloads, lyrics, settings, themes, visualizer, Now Playing.
- **Visual style**: mygo-music-style shell (sidebar + content + bottom player
  bar) with goktave's existing theme colors and accent presets.
- **MyGo version**: `github.com/egoist/mygo v0.8.3`. Requires `go 1.27.3`;
  installed Go is 1.27.2, so `GOTOOLCHAIN=auto` downloads the 1.27.3 toolchain
  (proxy verified reachable). Fallback: the pseudo-version used by mygo-music.
- **MPRIS**: keep the existing `internal/mpris` service in the GUI main. Do not
  also use `mygo.NowPlaying` (would register a second MPRIS provider).
- **Theme**: reuse `internal/ui.Themes` and `internal/ui.AccentPresets` as data,
  converting their `color.Color` values to `ui.Color`. No TUI behavior change.

## Module / build setup

1. `go get github.com/egoist/mygo@v0.8.3`
2. `go mod tidy` (bumps `go` directive to `1.27.3`).
3. Add `mygo.json` at repo root:
   - `name`: `Goktave`
   - `slug`: `goktave`
   - `identifier`: `dev.kush.goktave`
   - `version`: `0.1.0`
   - `main`: `./cmd/goktave-gui`
   - `linux.webview`: `false`
   - `linux.categories`: `["AudioVideo", "Audio"]`
4. Optional `resources/icon.png` (1024×1024). Add later; not required to run.
5. `.gitignore`: add `/goktave-gui`.
6. Add `tool github.com/egoist/mygo/cmd/mygo` for `go tool mygo build`
   (packaging phase).

## Shared backend bootstrap

Extract the dependency graph from `cmd/goktave/main.go` into
`internal/backend/backend.go`:

```go
type Backend struct {
    Config *config.Config
    DB     *db.DB
    Engine *engine.DefaultEngine
    Player *player.Player
}

func CheckDependencies(cfg *config.Config) error
func New(cfg *config.Config) (*Backend, error)
func (b *Backend) Close()
```

`New` does:
- `db.New(cfg.DBPath)`
- load persisted `config` state (MaxCacheSizeGB, Theme, AccentOverride, VizMode)
- `player.NewSpeaker(cfg)` + `player.New(speaker)`
- `provider.NewYTMusicProvider(cfg.YTMusicKey)`
- `extractor.NewCachedExtractor(extractor.New(cfg), 4*time.Hour)`
- `engine.New(cfg, prov, ext, pl, database)`

`Close` stops the player then closes the DB (same order as current defers).

Both `cmd/goktave/main.go` and `cmd/goktave-gui/main.go` use it. Keep logger
init, flags, MPRIS wiring, and UI startup in each main.

## GUI package (`internal/gui/`)

| File | Responsibility |
|---|---|
| `app.go` | State, window, `post`/async helpers, tick, library refresh, actions |
| `view.go` | Root layout: sidebar + content + player bar + dialogs |
| `sidebar.go` | `ui.Sidebar` navigation |
| `search.go` | Search field, suggestions, search history, async `Search` |
| `pages.go` | Results, Now Playing, Lyrics, Playlists, Liked, History, Downloads |
| `queue.go` | Queue page + reorder/remove/clear |
| `player_bar.go` | Cover, metadata, transport, seek, volume, visualizer |
| `art.go` | Artwork fetch + `ui.DecodeBitmap` cache (off-main decode) |
| `settings.go` | Settings page; persist via `GetConfig`/`SaveConfig` |
| `theme.go` | Map `internal/ui.Themes`/`AccentPresets` to `ui.Theme` |
| `icons.go` | Small inline SVGs or Unicode fallbacks |
| `lrc.go` | (thin) uses shared `internal/lrc` |

### App state (sketch)

```go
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

type App struct {
    eng engine.Engine
    win *mygo.Window

    page   Page
    pageID string // active playlist name

    query         string
    suggestions   []string
    showSuggest   bool
    searching     bool
    searchSeq     int
    searchCancel  context.CancelFunc

    results        []provider.Track
    playlistTracks []provider.Track
    playlists      []db.Playlist
    liked          []provider.Track
    likedSet       map[string]bool
    history        []provider.Track
    downloads      []provider.Track
    queue          []provider.Track

    resultList, queueList, playlistList,
    likedList, historyList, downloadList, lyricList ui.ListState

    current   *provider.Track
    currentID string
    position  time.Duration
    state     player.State
    volume    float64
    bars      []float64

    lyricsRaw   string
    lyrics      []lrc.Line
    activeLyric int

    art       *artCache
    notice    string
    noticeErr bool

    // settings
    themeIdx, accentIdx, vizMode int
    cacheLimit                   float64

    // playlist dialogs
    newPlaylist     string
    showNewPlaylist bool
    deleteTarget    string
    showDelete      bool

    // optional test hook
    postFn func(func())
}
```

All state changes happen on the main thread. Background work posts through:

```go
func (a *App) post(fn func()) {
    if a.postFn != nil { a.postFn(fn); return }
    if a.win != nil { a.win.Update(fn) }
}
```

### Startup

```go
mygo.App.WhenReady(func() {
    app.Start() // creates window, then refreshes library
})
```

`Start` creates `mygo.NewWindow` with `Content: ui.View(a.view)`,
`StateKey: "main"`, title `Goktave`, `Width: 1180`, `Height: 760`,
`MinWidth: 860`, `MinHeight: 560`, then loads playlists/liked/history/downloads
in a goroutine and posts the results.

### Tick loop

The view is the tick: at the start of `view(c)`:
- `PollStatus()` → transient notice/toast.
- Read `GetPlayPosition`, `GetState`, `GetVolume`, `GetVisualizerBars(28)`.
- Detect current-track change by `VideoID`:
  - fetch artwork URL,
  - reset/parse lyrics,
  - refresh queue,
  - set window title.
- `GetLyrics()`; when changed, parse with `lrc.Parse`; when the active line
  changes, `lyricList.ScrollTo(idx, ui.Center)`.
- `c.After(120ms)` while playing/buffering, else `c.After(1s)`.
- Refresh active downloads map periodically.

### Async boundaries

- Search, suggestions, search history: goroutines with a token/context so stale
  results are dropped; post back to main.
- Play/queue/next/prev/seek/like/download/playlist ops: goroutines where they can
  touch the network or DB; post UI refresh.
- Engine methods are mutex-guarded and safe from any goroutine.

### Artwork

`artCache` keyed by `Track.ThumbURL`:
- main-thread `get(url) *ui.Bitmap` returns nil while loading and starts a load;
- worker does `http.Get` with a browser User-Agent, `io.ReadAll`,
  `ui.DecodeBitmap`, then posts the bitmap;
- keep a bounded map (e.g. clear at 200 entries) for simplicity.

### Feature mapping

| TUI | Native GUI |
|---|---|
| Search + suggestions (`s`, `/`) | Top search field + suggestion buttons, debounced async suggestions |
| Results list, enter/`a` | Results page; click row to play; context menu queue/like/download/playlist |
| Queue pane (`q`, K/J, x, c) | Queue page; drag reorder (single-row), Move Up/Down, Remove, Clear |
| Lyrics tab (`2`) | Synced lyrics inside Now Playing; auto-scroll active line |
| Playlists (`3`, C, D, p, P) | Playlists page: create dialog, delete, play all, add/remove tracks |
| Liked (`4`, `l`) | Liked page + heart buttons; liked IDs cached for fast rendering |
| History (`5`) | History page + play all |
| Downloads (`6`, `d`, x) | Downloads page + active progress + delete |
| Settings (`7`) | Settings page: cache limit/size, theme, accent, viz mode, recommendation mode, clear cache |
| Visualizer | Animated bars in the player bar |
| Album art | Native `ui.Image` from `Track.ThumbURL` |
| MPRIS | Existing service kept in GUI main |
| Volume `[` `]` | Volume popover + slider |
| Seek arrows | Seek slider (seek on release) + left/right shortcuts |
| Space / n / z | Space play-pause, next/prev buttons + shortcuts |

### Layout

- **Sidebar** (~220 DIP): Search, Now Playing, Queue, Playlists, Liked, History,
  Downloads, Settings. Uses `ui.Sidebar` with sections.
- **Top bar**: search input, Search button, spinner while searching.
- **Content**: header + virtualized `ui.List` of rows. Rows are
  `ui.ButtonBase` (click = play) with `ContextMenu` for actions; nested heart
  button toggles like.
- **Player bar** (bottom ~84 DIP): clickable cover (opens Now Playing),
  title/artist, prev/play-pause/next, seek slider + elapsed/total, volume
  popover (vertical `SliderBase`), visualizer.
- **Now Playing**: large cover, metadata/quality, transport/seek, synced lyrics.
- **Queue**: rows with index, playing marker, remove; context menu move/remove.
- **Dialogs**: create playlist (`ui.Dialog`/`ui.TextInput`), delete playlist
  confirmation, clear-cache confirmation (simple `ui.AlertDialog` or inline).

### Theme

In the view, copy `*c.Theme()`, set from the selected `ui.Themes` entry
converted to `ui.Color` (Background, Surface, SurfaceHover, SurfacePressed,
Text, TextMuted, Border, Accent, AccentText, AccentHover, AccentPressed,
Selection, Radius, Dark), apply `AccentOverride` if set, then `c.SetTheme(&t)`.
Persist theme/accent/viz/recommendation via engine config + `SaveConfig`.

## Shared LRC parser

Add `internal/lrc/lrc.go`:

```go
type Line struct { Time time.Duration; Text string }
func Parse(text string) []Line
func Active(lines []Line, at time.Duration) int
```

Move the parser from `internal/ui/helpers.go` here; keep thin wrappers
(`parseLRC`, `activeLyricIndex`) in the TUI so its tests and call sites stay
unchanged. `internal/ui.SyncedLine` becomes an alias of `lrc.Line`.

## Implementation phases

1. **Setup**: dependency, `go.mod`, `internal/backend`, `cmd/goktave-gui`
   skeleton, window opens with placeholder layout.
2. **Shell + playback**: theme, sidebar, top search bar, results list, player
   bar, artwork, play/pause/next/prev/seek/volume, visualizer, notices.
3. **Library**: queue, playlists, liked, history, downloads + context menus and
   create/delete dialogs.
4. **Extras**: Now Playing page with synced lyrics, settings, theme/accent
   switching, `mygo.json`, optional icon, README section.
5. **Verification**: build, vet, tests, manual smoke run.

## Testing

- `go build ./...`
- `go test ./...`
- `go vet ./...`
- `internal/gui` view tests with `ui.NewTester` and a fake engine that embeds
  `engine.Engine` and overrides only the methods used (search, play, queue,
  liked, playlists, state).
- `internal/lrc` parser unit tests.
- Manual: `go run ./cmd/goktave-gui` → search, play, pause, next, seek, queue
  reorder, like, playlist create/play, lyrics, settings, theme switch.

## Risks / notes

- MyGo v0.8.3 API may differ slightly from `main` docs; fix at compile time or
  use the mygo-music pseudo-version.
- Go 1.27.3 toolchain download needed on first build.
- MyGo native UI needs GTK 3 at runtime on Linux (present: 3.24.52) and a
  display (Wayland/X11 present).
- Do not run the TUI and GUI simultaneously against the same bbolt DB
  (`goktave.db` file lock).
- Engine network calls must not run on the UI main thread.
- `GetQueue`/`GetActiveDownloads` allocate; avoid calling them every frame.
