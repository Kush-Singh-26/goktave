---
title: "Architecture"
weight: 60
description: "Package structure and internal design of Goktave."
---

## Package Layout

```
cmd/goktave/          Entry point, dependency wiring
internal/
  config/             Configuration defaults and persistence
  provider/           YouTube Music API client
  extractor/          yt-dlp subprocess wrapper
  player/             Audio playback and FFT visualizer
  engine/             Core business logic, state, queue
  ui/                 Bubbletea TUI components
  db/                 bbolt database
  mpris/              MPRIS2 D-Bus service
  logger/             Structured logging
  thumbnail/          ASCII thumbnail rendering
```

## Data Flow

1. **Search**: User types query → `provider` calls YouTube Music API → results displayed in TUI
2. **Playback**: User selects track → `extractor` gets stream URL via yt-dlp → `player` decodes with ffmpeg → PCM output via oto
3. **Preloading**: Next track in queue is preloaded during playback for gapless transitions
4. **Lyrics**: `provider` fetches synced LRC from lrclib.net → displayed in real-time alongside playback

## Key Dependencies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — TUI styling
- [oto](https://github.com/ebitengine/oto) — Audio output
- [bbolt](https://go.etcd.io/bbolt) — Embedded database
- [godbus](https://github.com/godbus/dbus) — D-Bus for MPRIS2
