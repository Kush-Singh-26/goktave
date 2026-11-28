---
title: "Architecture"
weight: 100
description: "Package layout, data flow, storage, and concurrency."
---

Goktave is a Go application with one engine and three frontends: the Bubble Tea TUI, the MyGo/GTK GUI, and the headless HTTP server.

## Package layout

```
cmd/
  goktave/            TUI entry point and --serve mode
  goktave-gui/        Native GUI entry point
internal/
  backend/            Wires config, database, provider, extractor, player, engine
  config/             Defaults, scoring weights, environment overrides
  db/                 bbolt storage and buckets
  engine/             Playback, queue, history, downloads, cache, lyrics, recommendations
  extractor/          yt-dlp wrapper with an in-memory URL cache
  gui/                MyGo/GTK views, settings, artwork color extraction
  logger/             JSON file logger
  lrc/                LRC parsing and active-line lookup
  mpris/              MPRIS2 D-Bus service
  player/             ffmpeg → PCM → oto playback and FFT visualizer
  provider/           YouTube Music API client
  scrobble/           ListenBrainz submission
  server/             HTTP API
  thumbnail/          Half-block album art rendering
  ui/                 Bubble Tea model, views, components, themes
```

## Startup flow

1. `config.Default()` builds paths and defaults.
2. `logger.Init` opens `goktave.log`.
3. `backend.CheckDependencies` verifies `ffmpeg` and `yt-dlp`.
4. `backend.New` opens bbolt, restores saved settings, creates the speaker, provider, extractor, and engine.
5. The selected frontend starts: TUI, GUI, or HTTP server.

The GUI and TUI call the same `backend.New`, which is why they share state and cannot run simultaneously.

## Data flow

### Search

```
UI → provider.Search → YouTube Music API → []Track → results list
```

Suggestions use a separate endpoint and are debounced by the UI.

### Playback

```
Play(track)
  → extractor.Extract(videoID)        yt-dlp returns a stream URL
  → player.Play(url)                  ffmpeg decodes to PCM
  → oto writes PCM to the device
  → visualizer consumes the PCM buffer
```

The extractor caches resolved URLs for four hours. Downloaded tracks skip extraction entirely and play from disk.

### Preloading

When a track starts, the engine resolves the next queue entry in a goroutine with a 15-second timeout. The result is stored on the engine so the next transition can start without another `yt-dlp` call.

### Recommendations

Playback events update per-track and per-artist statistics. The recommender scores candidate tracks using those stats, likes, cache state, completion, skips, and recency, then applies the weights for the active mode. The score is used to build "Up Next" tracks and to drive smart shuffle.

## Storage

bbolt database at `~/.config/goktave/goktave.db`:

| Bucket | Contents |
|---|---|
| `Tracks` | Track metadata, including `LocalPath` and `LastPlayed` |
| `Likes` | Liked video IDs |
| `History` | Playback history |
| `SearchHistory` | Recent searches |
| `Playlists` | Playlist names and track IDs |
| `State` | Saved config (`config` key) and resume state |
| `PlaybackEvents` | Raw play/pause/seek/complete/skip events |
| `TrackStats` | Aggregated per-track statistics |
| `ArtistStats` | Aggregated per-artist statistics |

The queue is also snapshotted to `queue.json`, and the audio cache lives outside the database in `~/.cache/goktave/audio/`.

## Concurrency

- The engine guards mutable state with a read/write mutex.
- Downloads run in background goroutines with a five-minute timeout.
- Cache pruning walks the cache directory without holding the engine lock, so the UI does not stall.
- The extractor has a circuit breaker (three failures in 60 seconds) and retries failed extractions up to three times.
- The HTTP server and MPRIS callbacks enter through the same engine methods as the TUI.

## Dependencies

| Library | Role |
|---|---|
| `charm.land/bubbletea/v2` | TUI runtime |
| `charm.land/bubbles/v2` | TUI components |
| `charm.land/lipgloss/v2` | TUI styling |
| `github.com/ebitengine/oto/v3` | Audio output (CGO) |
| `github.com/egoist/mygo` | Native GUI toolkit |
| `github.com/godbus/dbus/v5` | MPRIS2 |
| `github.com/madelynnblue/go-dsp` | FFT for the visualizer |
| `go.etcd.io/bbolt` | Embedded database |
| `golang.org/x/image` | Image scaling for album art |

External binaries: `ffmpeg` and `yt-dlp`.
