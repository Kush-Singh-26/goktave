# goktave

```
█▀▀▀█  █▀▀▀█  █  ▄▀  ▀▀█▀▀  █▀▀▀█  █   █  █▀▀▀█
█ ▀▀█  █   █  █▀▀▄     █    █▀▀▀█  █   █  █▀▀▀ 
▀▀▀▀▀  ▀▀▀▀▀  ▀  ▀     ▀    ▀   ▀   ▀▀▀   ▀▀▀▀▀
```

A terminal-based (TUI) music streaming system that plays audio from YouTube Music, with an optional native desktop GUI.

---

## Native GUI

A native GTK desktop app built with [MyGo](https://github.com/egoist/mygo) shares the same backend, database, downloads, MPRIS and login state as the TUI:

```bash
go run ./cmd/goktave-gui                 # development
CGO_ENABLED=1 go tool mygo build         # package into build/<platform>/
sh build/linux-amd64/install.sh          # install for this user
```

It needs GTK 3 at runtime. Do not run the TUI and GUI at the same time — they share the same bbolt database file.

The window draws with MyGo's CPU renderer so the process doesn't load Mesa's ~50 MB OpenGL stack; set `MYGO_GPU=1` to draw with the GPU instead.

`CGO_ENABLED=1` matters: oto's audio output needs cgo, which `mygo build` disables by default. Packaging is driven by `mygo.json` (name, identifier, version, icon and `linux.command`); the icon is `resources/icon.png`, also embedded so unbundled runs show it. `install.sh` puts the app in `~/.local/goktave.app`, a `goktave` command in `~/.local/bin`, and an entry in the applications menu; `sh build/linux-amd64/install.sh --uninstall` removes it. The GUI installs as `goktave`, so it shadows the TUI binary of the same name when `~/.local/bin` comes first on `PATH`.

GUI shortcuts: `space` play/pause, `n`/`p` next/previous, `left`/`right` seek 10s, `/` or `s` focus search, `q` queue, `l` liked, `h` history, `d` downloads.

## Features

- **Search** — Search YouTube Music directly from the terminal
- **Streaming** — Stream audio via yt-dlp + ffmpeg; no YouTube Premium required
- **Queue** — View, add, remove, reorder, and clear the playback queue; auto-populated with "Up Next" radio tracks
- **Playback** — Play, pause, next, previous, volume control
- **Audio Visualizer** — Real-time FFT-based spectrum analyzer in the TUI
- **Lyrics** — Synced LRC lyrics via [lrclib.net](https://lrclib.net) with YouTube Music fallback; cached to disk with downloads
- **Preloading** — Next track is preloaded during playback for near-gapless transitions
- **Downloads** — Download tracks for offline playback with LRU cache eviction
- **Playlists** — Create, delete, and play custom playlists; add tracks from search results
- **Likes** — Like/unlike tracks; view all liked tracks
- **History** — Automatic playback history with navigation back to previous tracks
- **Search Suggestions** — Autocomplete suggestions from YouTube Music as you type
- **Album Art** — Truecolor half-block artwork rendered natively in the now-playing panel (aspect-correct, auto-sized to your terminal)
- **Themes** — 4 built-in color themes: Terracotta, Catppuccin Mocha, Nord, Everforest
- **MPRIS2** — Integrates with Linux desktop media keys and notification area (GNOME, KDE, etc.)
- **Database** — Persistent storage via bbolt for likes, history, playlists, tracks, and settings
- **Logging** — Built-in logging facility for debugging

## Dependencies

- **ffmpeg** — Audio decoding, PCM streaming and album art processing
- **yt-dlp** — YouTube stream URL extraction

Install on Fedora:
```bash
sudo dnf install ffmpeg
pip install yt-dlp
# or standalone binary:
sudo curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp && sudo chmod +x /usr/local/bin/yt-dlp
```

> **Note:** Keep yt-dlp up to date (`pip install -U yt-dlp`). YouTube frequently changes its stream URL requirements, and outdated yt-dlp versions cause playback failures. If your yt-dlp lives outside `PATH`, point goktave at it with the `YTDLP_PATH` environment variable.

> **Sony earbuds (e.g. WF-C150, AAC-only):** goktave already streams bestaudio (Opus ~128–160k) and decodes to 44.1kHz via libsoxr to match BT AAC — AAC in the Sony app *is* your best transport, leave DSEE on. Lock Linux to AAC with:
> ```bash
> pactl list sinks | grep -i -A2 -B2 codec   # should say aac, not sbc
> pw-dump | grep -i -A3 bluez5.codecs        # prefer [aac sbc], avoid HSP/HFP mic profile
> ```
> Keep goktave volume at 100% and control loudness on the buds. If Now Playing shows `⚠ low-cache`, delete that download — it predates the bestaudio fix and will re-fetch at full quality.

## Build

```bash
git clone https://github.com/Kush-Singh-26/goktave
cd goktave
go build -o goktave ./cmd/goktave
```

Requires Go 1.27.3+ and a C compiler (oto uses CGO for audio output). With an older Go, `GOTOOLCHAIN=auto` downloads the needed toolchain.

## Development checks

Run tests for the main app and the standalone audio spike module with:

```bash
go test ./...
(cd spike && go test ./...)
```

## Usage

```bash
./goktave
```

### Keybindings

| Key | Action |
|---|---|
| `s` / `/` | Focus search |
| `up` / `k`, `down` / `j` | Navigate lists |
| `enter` | Play selected track |
| `space` | Play / Pause |
| `n` | Next track |
| `z` | Previous track |
| `q` | Focus queue |
| `K`, `J` | Move item up/down in queue |
| `x` | Remove from queue |
| `c` | Clear queue |
| `a` | Add selected track to queue |
| `l` | Toggle like |
| `d` | Download track |
| `S` | Shuffle queue |
| `[`, `]` | Volume down / up |
| `left` / `right` (or `,` / `.`) | Seek ±5s |
| `p` | Add to playlist |
| `C` | Create playlist |
| `D` | Delete playlist |
| `P` | Play entire playlist |
| `1`–`7` | Switch tabs (Results, Lyrics, Playlists, Liked, History, Downloads, Settings) |
| `?` | Toggle full help |
| `ctrl+c` | Quit |

## Themes

Switch themes in the Settings tab (accessible via `7`):

- **Terracotta** (default) — Warm earth tones
- **Catppuccin Mocha** — Popular pastel dark theme
- **Nord** — Arctic, bluish pastel theme
- **Everforest** — Green, warm forest tones

## Architecture

```
cmd/goktave/main.go      — Entry point, dependency wiring
internal/
  config/                — Configuration defaults and persistence
  provider/              — YouTube Music API client (search, suggestions, radio, lyrics)
  extractor/             — yt-dlp subprocess wrapper for stream URL extraction
  player/                — Audio playback via ffmpeg → PCM → oto, FFT visualizer
  engine/                — Core business logic, state, queue, history, downloads, cache, LrcLib lyrics
  ui/                    — Bubbletea TUI: model, update, view, components, themes
  db/                    — bbolt database for likes, history, playlists, tracks
  mpris/                 — MPRIS2 D-Bus service for media keys and desktop integration
  logger/                — Structured logging
  thumbnail/             — Native half-block thumbnail rendering
```

---

Built with [Bubbletea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss), [oto](https://github.com/ebitengine/oto), [bbolt](https://go.etcd.io/bbolt), and [godbus](https://github.com/godbus/dbus).
