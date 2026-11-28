---
title: "Development"
weight: 110
description: "Build, test, extend themes, and work on the API."
---

## Prerequisites

- Go 1.27.3+
- A C compiler (CGO is required by `oto`)
- `ffmpeg` and `yt-dlp` for manual testing
- GTK 3 development files if you work on the GUI

## Build and test

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

Build the TUI and GUI binaries:

```bash
go build -o goktave ./cmd/goktave
go run ./cmd/goktave-gui
```

The repository includes focused tests for the engine, database, recommendations, playback events, LRC parsing, and the GUI settings round-trip. Run a single package while iterating:

```bash
go test ./internal/engine -run Recommender -v
```

## Project layout

| Area | Where to start |
|---|---|
| Playback and queue | `internal/engine/playback.go`, `queue.go` |
| Downloads and cache | `internal/engine/downloader.go`, `cache.go` |
| Recommendations | `internal/engine/recommender.go` |
| Lyrics | `internal/engine/lyrics.go`, `lrclib.go`, `internal/lrc` |
| TUI state and keys | `internal/ui/update.go`, `model.go`, `view.go` |
| Themes | `internal/ui/palette.go` |
| GUI pages | `internal/gui/view.go`, `app.go` |
| HTTP routes | `internal/server/server.go` |
| Storage | `internal/db/` |
| MPRIS | `internal/mpris/mpris.go` |
| Scrobbling | `internal/scrobble/listenbrainz.go` |

## Adding a theme

Themes are entries in the `Themes` slice in `internal/ui/palette.go`. Each entry needs a name and a full palette:

```go
{
    Name:         "My Theme",
    BgBase:       lipgloss.Color("#101014"),
    BgPanel:      lipgloss.Color("#17171d"),
    BgElevate:    lipgloss.Color("#202028"),
    BgHover:      lipgloss.Color("#202028"),
    FgPrimary:    lipgloss.Color("#f2f2f7"),
    FgSub:        lipgloss.Color("#c7c7d1"),
    FgMuted:      lipgloss.Color("#8a8a99"),
    FgGhost:      lipgloss.Color("#4a4a57"),
    BorderDim:    lipgloss.Color("#2a2a33"),
    BorderMid:    lipgloss.Color("#3a3a47"),
    SurfaceDeep:  lipgloss.Color("#1c1c24"),
    Accent:       lipgloss.Color("#7aa2f7"),
    AccentBright: lipgloss.Color("#9ab8ff"),
    AccentDim:    lipgloss.Color("#4d6fbf"),
    AccentFaint:  lipgloss.Color("#2f447a"),
    Warm:         lipgloss.Color("#e0af68"),
    Danger:       lipgloss.Color("#f7768e"),
    Ok:           lipgloss.Color("#9ece6a"),
    Spectrum:     []string{"#2f447a", "#4d6fbf", "#7aa2f7", "#f2f2f7"},
},
```

The theme appears automatically in both frontends because the GUI reads `tui.Themes`. Keep `Spectrum` to four colors; gradients and the visualizer interpolate across it.

## Adding an accent preset

Append a hex color to `AccentPresets` in `internal/ui/palette.go`. The first entry is the empty string, which means "theme default". The TUI and GUI both cycle the list.

## Adding a visualizer mode

1. Add a value to the `VizColorMode` constants and its `String()` method.
2. Update the modulo count in `internal/ui/settings.go` (currently `% 4`).
3. Add the label to the GUI segmented control in `internal/gui/view.go`.
4. Handle the mode where bars are colored.

## Adding an HTTP endpoint

Routes are registered in `internal/server/server.go`. Follow the existing pattern:

```go
s.mux.HandleFunc("POST /my/route", func(w http.ResponseWriter, r *http.Request) {
    v, _ := strconv.Atoi(r.URL.Query().Get("v"))
    if err := s.eng.DoSomething(v); err != nil {
        writeErr(w, err)
        return
    }
    ok(w)
})
```

Keep handlers thin. Business logic belongs in `internal/engine`, and every mutation should be safe to call from the TUI, GUI, or server.

## Logging

Use the shared logger:

```go
logger.L.Debug("preload successful", "title", track.Title)
logger.L.Error("download failed", "err", err)
```

Logs go to `~/.config/goktave/goktave.log` as JSON at debug level. Avoid logging tokens or other secrets.

## GUI packaging

Packaging is driven by `mygo.json` and the MyGo CLI:

```bash
CGO_ENABLED=1 go tool mygo build
sh build/linux-amd64/install.sh
```

`CGO_ENABLED=1` is required because `mygo build` otherwise disables CGO and the audio backend fails. The generated installer supports `--uninstall` and leaves user data in place.

## Manual test checklist

Before opening a pull request, exercise:

- Search, suggestions, and playing a result.
- Pause, next, previous, seek, and volume.
- Queue add, reorder, remove, clear, and smart shuffle.
- Like, playlist create/add/remove/play, and history.
- Download a track, play it offline, then delete it.
- Switch themes, accents, and visualizer modes; restart and confirm they persist.
- `goktave --serve`, then `curl /state`.
- If the change touches the GUI, build it and check the settings round-trip.
