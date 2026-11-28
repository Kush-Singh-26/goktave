---
title: "Features"
weight: 40
description: "Search, streaming, queue, lyrics, downloads, playlists, and desktop integration."
---

## Search and suggestions

Search runs against YouTube Music from the TUI. As you type, Goktave fetches autocomplete suggestions; `up` / `down` moves through them and `tab` completes the highlighted one. Press `enter` to run the search.

Results show title, artist, duration, and whether the track is already downloaded. Press `enter` to play, `a` to queue, `p` to add to a playlist, or `P` to play the whole result list.

## Streaming

Playback is a three-stage pipeline:

1. `yt-dlp` resolves a `bestaudio` stream URL.
2. `ffmpeg` decodes it to PCM.
3. `oto` writes PCM to the default audio device.

Nothing is written to disk for a normal stream. YouTube Premium is not required.

## Queue and radio

The queue is the source of truth for what plays next.

- Add results or library tracks with `a`.
- Focus the queue with `q`; reorder with `K` / `J`, remove with `x`, clear with `c`.
- Play any queue entry with `enter`.
- `n` / `z` move forward and backward.
- `S` runs a smart shuffle.
- The queue is saved to `queue.json` and restored on launch.

As a track finishes, Goktave appends related "Up Next" tracks so playback continues without manual input.

## Recommendations and smart shuffle

The recommendation engine scores candidates from playback statistics, likes, cache state, and recent skips. Three modes change the weighting:

| Mode | Best for |
|---|---|
| `balanced` | Everyday listening; a mix of known and new. |
| `familiar` | Favourites and artists you already like. |
| `discover` | More variety and fewer repeated artists. |

Cycle modes with `M` in the TUI or pick one in the GUI settings. Smart shuffle (`S`) reorders the queue using the same signals.

## Preloading

While a track plays, Goktave resolves the next queue entry in the background. When the current track ends, playback can start almost immediately instead of waiting for `yt-dlp`. The preload has its own 15-second timeout and does not block the UI.

## Lyrics

Synced lyrics come from [lrclib.net](https://lrclib.net), with a YouTube Music fallback. The **Lyrics** tab (`2`) highlights the current line as the track plays. Lyrics are cached beside downloads as `.lrc` files, so they survive offline playback.

In the GUI, nudge the highlight with the `−0.5s` / `+0.5s` controls if a track's timing is slightly off. The offset is saved.

## Downloads and offline cache

Press `d` on a selected track to download it. Downloads run in the background and are stored in `~/.cache/goktave/audio/`.

- The default cache budget is **1.0 GB**.
- When the budget is exceeded, Goktave evicts the **least recently played** downloads first, along with their `.lrc` files.
- Change the budget in Settings (`+` / `-`).
- Clear everything with `X` in Settings, or **Clear cache** in the GUI.
- The **Downloads** tab (`6`) lists cached tracks and can play them all with `P`.
- Press `x` there to delete a single download.

Downloaded tracks play without contacting YouTube for a stream URL.

## Playlists, likes, and history

- **Playlists** (`3`): create with `C`, delete with `D`, add the selected track with `p`, play with `P`. Inside a playlist, `x` removes the selected track.
- **Likes** (`4`): toggle with `l`, play all with `P`. Likes feed the recommendation engine.
- **History** (`5`): automatic playback history, newest first; play all with `P`.

All three persist in the bbolt database.

## Album art and visualizer

The now-playing panel renders album art as truecolor half-blocks, aspect-correct and sized to the terminal. A real-time FFT spectrum analyzer sits alongside it.

The visualizer supports four color modes: **Theme Gradient**, **Accent Solid**, **Rainbow**, and **Dual Color**. Change it in Settings.

## Themes and accents

Goktave ships with 11 themes and a set of accent presets. See [Themes](/docs/themes.html) for the full list.

## MPRIS2

On Linux, Goktave registers an MPRIS2 service over D-Bus. Media keys, desktop media widgets, lock-screen controls, and MPRIS clients can play, pause, skip, seek, and read track metadata.

MPRIS also runs in headless `--serve` mode, so a remote client can control playback.

## HTTP API

`goktave --serve` exposes the player over a local HTTP API: state, search, queue, playback, likes, history, lyrics, downloads, playlists, and visualizer data. See [HTTP API](/docs/http-api.html).

## Native GUI

The optional GTK 3 app uses the same backend, database, downloads, MPRIS service, and login state as the TUI. It adds a sidebar, artwork-derived accent colors, recommendation controls, and ListenBrainz scrobbling. See [Native GUI](/docs/gui.html).
