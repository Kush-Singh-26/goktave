---
title: "Getting Started"
weight: 10
description: "Install Goktave and play your first track from the terminal."
---

Goktave is a terminal music player for YouTube Music. It searches the catalog, streams audio through `yt-dlp` and `ffmpeg`, and keeps your queue, likes, playlists, history, and downloads in a local database. An optional GTK desktop app shares the same backend.

## What you need

| Requirement | Why |
|---|---|
| **Go 1.27.3+** | Builds the TUI and GUI. The audio library uses CGO, so a C compiler is required. |
| **ffmpeg** | Decodes audio and feeds PCM to the speaker. |
| **yt-dlp** | Resolves YouTube Music stream URLs. Keep it current. |
| **A truecolor terminal** | Recommended for album art and the visualizer. |

{{< callout type="tip" title="Shortcut" >}}
Already have the dependencies? Jump to [Build and run](#build-and-run).
{{< /callout >}}

## Install the dependencies

### Fedora

```bash
sudo dnf install ffmpeg
pip install yt-dlp
```

### Ubuntu / Debian

```bash
sudo apt install ffmpeg
pip install yt-dlp
```

### Arch

```bash
sudo pacman -S ffmpeg yt-dlp
```

If you prefer a standalone `yt-dlp` binary:

```bash
sudo curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp \
  -o /usr/local/bin/yt-dlp
sudo chmod +x /usr/local/bin/yt-dlp
```

Verify both tools:

```bash
ffmpeg -version
yt-dlp --version
```

## Build and run

```bash
git clone https://github.com/Kush-Singh-26/goktave
cd goktave
go build -o goktave ./cmd/goktave
./goktave
```

You can also install the TUI with Go:

```bash
CGO_ENABLED=1 go install github.com/Kush-Singh-26/goktave/cmd/goktave@latest
```

## First run

1. Start `goktave`. The TUI opens on the **Results** tab with the search bar focused.
2. Type a song or artist and press `enter`. (If another pane has focus, press `/` or `s` first.)
3. Use `j` / `k` (or the arrow keys) to highlight a result.
4. Press `enter` to play it, or `a` to add it to the queue.
5. Press `space` to pause and resume, `n` for the next track, and `z` for the previous one.
6. Press `7` to open **Settings**, where you can change the theme, accent color, visualizer, and cache limit.

The queue fills with related "Up Next" tracks as playback continues. Press `q` to focus it.

## Where your data lives

| Path | Contents |
|---|---|
| `~/.config/goktave/goktave.db` | bbolt database: likes, history, playlists, settings, playback stats |
| `~/.config/goktave/queue.json` | Saved queue |
| `~/.config/goktave/goktave.log` | JSON logs (debug level) |
| `~/.cache/goktave/audio/` | Downloaded audio and cached `.lrc` lyrics |

The cache defaults to **1.0 GB** and evicts the least recently played downloads first.

## Next steps

- [Installation](/docs/installation.html) — dependencies, GUI packaging, and uninstall.
- [Configuration](/docs/configuration.html) — every setting and where it is stored.
- [Keybindings](/docs/keybindings.html) — the full TUI and GUI shortcut reference.
- [Features](/docs/features.html) — queue, lyrics, downloads, recommendations, and more.
