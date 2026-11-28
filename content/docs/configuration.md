---
title: "Configuration"
weight: 30
description: "Settings, storage paths, environment variables, and resetting state."
---

Goktave has **no configuration file to hand-edit**. Defaults live in code, and the settings you change in the TUI or GUI are saved as JSON inside the bbolt database.

## Storage paths

| Path | Contents |
|---|---|
| `~/.config/goktave/goktave.db` | bbolt database (settings, likes, history, playlists, stats) |
| `~/.config/goktave/queue.json` | Saved queue |
| `~/.config/goktave/goktave.log` | JSON log file at debug level |
| `~/.cache/goktave/audio/` | Audio downloads and cached `.lrc` lyrics |

The database keeps settings under the `State` bucket with the key `config`. Only the fields the frontends persist are restored on startup.

## TUI settings

Press `7` to open the **Settings** tab.

| Row | Keys | Effect |
|---|---|---|
| Cache Limit | `+` / `-` | Adjust the download cache budget in 0.1 GB steps (minimum 0.1 GB) |
| Current Cache Size | — | Read-only total of the audio cache |
| UI Theme | `left` / `right` / `enter` | Cycle through the 11 built-in themes |
| Accent Color | `left` / `right` / `enter` | Cycle accent presets, including "theme default" |
| Visualizer | `left` / `right` / `enter` | Cycle Theme Gradient, Accent Solid, Rainbow, Dual Color |
| — | `X` | Clear the entire download cache |

Use `j` / `k` or the arrow keys to move between rows. Theme, accent, visualizer, and cache limit persist across restarts.

## GUI settings

The GUI exposes the same playback and cache controls plus a few desktop-only options:

- **Theme** and **accent** selectors.
- **Colour accents from the current artwork** — derives the accent color from album art.
- **Visualizer** mode.
- **Recommendation mode** — `balanced`, `familiar`, or `discover`.
- **ListenBrainz scrobbling** — enable, paste a token, and use **Test**.
- **Lyrics offset** — adjusted with the `−0.5s` / `+0.5s` controls on the lyrics page and persisted.

## Recommendation modes

The mode changes the weights used when Goktave builds the "Up Next" queue.

| Mode | Behaviour |
|---|---|
| `balanced` | Mixes familiar tracks with new material. Default. |
| `familiar` | Boosts liked tracks, liked artists, and completed plays; reduces same-artist penalties. |
| `discover` | Weakens the liked-track boost and increases same-artist and artist-streak penalties. |

Switch modes in the TUI with `M`, or in the GUI settings page.

## Environment variables

| Variable | Used by | Effect |
|---|---|---|
| `YTDLP_PATH` | TUI, GUI, server | Path to the `yt-dlp` binary. Defaults to `yt-dlp`. |
| `MYGO_GPU` | GUI only | Set to `1` to use the GPU renderer. By default the GUI uses MyGo's CPU renderer to avoid loading Mesa's OpenGL stack. |

## Defaults worth knowing

| Setting | Default |
|---|---|
| Cache limit | 1.0 GB |
| Theme | Terracotta |
| Accent | Theme default |
| Visualizer | Theme Gradient |
| Recommendation mode | `balanced` |
| Volume step | 5% |
| Preload threshold | 90% of the current track |
| Download timeout | 5 minutes |
| Preload timeout | 15 seconds |

## Reset and backup

Quit Goktave first — do not copy or delete the database while it is open.

**Back up everything:**

```bash
cp ~/.config/goktave/goktave.db ~/goktave-backup.db
cp ~/.config/goktave/queue.json ~/goktave-queue-backup.json
```

**Reset the database** (likes, history, playlists, settings):

```bash
rm ~/.config/goktave/goktave.db
```

Goktave recreates it on the next launch.

**Reset only downloads:**

```bash
rm -rf ~/.cache/goktave/audio
```

You can also clear the cache from the Settings tab with `X`, or from the GUI with **Clear cache**.

## Logs

The log is JSON, one record per line, at debug level:

```bash
tail -f ~/.config/goktave/goktave.log
```

Logs include startup, dependency checks, playback events, preload results, cache pruning, and errors. They are useful when reporting a playback problem.
