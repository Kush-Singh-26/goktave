---
title: "Native GUI"
weight: 70
description: "Build, install, and use the GTK desktop app."
---

Goktave has an optional native desktop app built with [MyGo](https://github.com/egoist/mygo). It is a second frontend over the same engine, database, downloads, MPRIS service, and login state as the TUI — not a separate player.

## Requirements

- **GTK 3** at runtime.
- Go 1.27.3+ and a C compiler.
- The same `ffmpeg` and `yt-dlp` dependencies as the TUI.

The GUI defaults to MyGo's CPU renderer, which avoids loading Mesa's OpenGL stack (roughly 50 MB of libraries). Set `MYGO_GPU=1` to use the GPU renderer instead.

## Run in development

```bash
go run ./cmd/goktave-gui
```

## Build and install

```bash
CGO_ENABLED=1 go tool mygo build
sh build/linux-amd64/install.sh
```

Packaging is configured by `mygo.json` (name, identifier, version, icon, and the `linux.command` entry). The icon lives in `resources/icon.png` and is also embedded, so unbundled runs show it.

The installer places the app in `~/.local/goktave.app`, a `goktave` command in `~/.local/bin`, and a desktop entry in the applications menu.

{{< callout type="warning" title="Command name clash" >}}
The GUI installs a command named `goktave`, the same name as the TUI. If `~/.local/bin` comes before your TUI install location on `PATH`, `goktave` launches the GUI. Use an explicit path to choose.
{{< /callout >}}

## Uninstall

```bash
sh build/linux-amd64/install.sh --uninstall
```

This removes the app bundle, command, and desktop entry but leaves the database, downloads, and settings untouched.

## Layout

The window has a sidebar and a main content area.

| Sidebar item | Contents |
|---|---|
| **Search** | Query field, suggestions, and results |
| **Queue** | Current queue with reorder and remove controls |
| **Liked** | Liked tracks |
| **History** | Recently played tracks |
| **Downloads** | Cached tracks and cache controls |
| **Settings** | Playback, cache, appearance, recommendations, and scrobbling |

The player bar at the bottom has transport controls, a seek slider, volume, and the current track. Its sleep-timer menu offers 15/30/45-minute and 1-hour timers, plus **Stop after this track**. The lyrics view highlights the active line and provides `−0.5s` / `+0.5s` offset controls.

## Shortcuts

| Key | Action |
|---|---|
| <kbd>space</kbd> | Play / pause |
| <kbd>left</kbd> / <kbd>right</kbd> | Seek back / forward 10 seconds |
| <kbd>n</kbd> | Next track |
| <kbd>p</kbd> | Previous track |
| <kbd>/</kbd> or <kbd>s</kbd> | Focus search |
| <kbd>q</kbd> | Queue |
| <kbd>l</kbd> | Liked |
| <kbd>h</kbd> | History |
| <kbd>d</kbd> | Downloads |

## Settings

The GUI settings page covers:

- **Cache limit** — slider from 0.1 GB to 10 GB, plus **Clear cache**.
- **Theme** — all 11 themes.
- **Accent** — theme default or a preset, plus artwork-derived accents.
- **Visualizer** — Gradient, Solid, Rainbow, Dual.
- **Recommendation mode** — `balanced`, `familiar`, `discover`.
- **ListenBrainz** — enable scrobbling, paste a token, and test the connection.

A listen is submitted after half the track or four minutes.

## Shared state and limitations

The TUI and GUI use the same files:

- `~/.config/goktave/goktave.db`
- `~/.config/goktave/queue.json`
- `~/.cache/goktave/audio/`

**Do not run both at once.** bbolt permits a single writer, and the second process will block or fail. Quit one before starting the other.

Changes made in either frontend are visible to the other after a restart.
