---
title: "Troubleshooting"
weight: 90
description: "Fix dependency, playback, database, audio, and GUI problems."
---

Start with the log file:

```bash
tail -f ~/.config/goktave/goktave.log
```

It is JSON, one record per line, and records dependency checks, playback events, preload results, cache pruning, and errors.

## `ffmpeg not found` or `yt-dlp not found`

Goktave checks both programs at startup and exits if either is missing.

```bash
which ffmpeg
which yt-dlp
```

Install them with your package manager, or point Goktave at a non-standard `yt-dlp`:

```bash
YTDLP_PATH=/path/to/yt-dlp goktave
```

## Playback starts and immediately fails

The usual cause is an outdated `yt-dlp`. YouTube changes stream requirements frequently.

```bash
yt-dlp --version
pip install -U yt-dlp
```

If you installed a standalone binary, download the latest release again.

Also confirm `ffmpeg` can run:

```bash
ffmpeg -version
```

## `⚠ low-cache` on a downloaded track

The file was cached by an older version that fetched a lower-quality stream. Delete that download and fetch it again:

1. Open **Downloads** (`6`).
2. Select the track.
3. Press `x`.
4. Press `d` on the track again.

## Database is locked or the app hangs at startup

bbolt allows one writer. The TUI, GUI, and `--serve` all open the same database.

- Quit every Goktave process before starting another.
- Check for a stale process:

```bash
pgrep -af goktave
```

- If a process is stuck, terminate it and relaunch.

## No audio output

1. Check the system volume and the selected output device.
2. Confirm another application can play sound.
3. Look for `initialize audio` errors in the log.
4. On Linux, verify the sink:

```bash
pactl list short sinks
```

### Bluetooth earbuds

Goktave streams `bestaudio` (usually Opus around 128–160 kbps) and decodes to 44.1 kHz. For AAC-only earbuds, prefer the AAC codec and avoid the HSP/HFP microphone profile:

```bash
pactl list sinks | grep -i -A2 -B2 codec
pw-dump | grep -i -A3 bluez5.codecs
```

Keep Goktave at 100% volume and adjust loudness on the earbuds.

## MPRIS controls do not appear

MPRIS2 requires D-Bus and a desktop session that watches for media players.

- Confirm you are in a graphical session.
- Check for the service:

```bash
busctl --user list | grep -i goktave
```

- Logs contain a warning if MPRIS failed to start. Playback still works without it.

## Cache keeps growing

The default budget is 1.0 GB. Lower it in **Settings** with `-`, or clear it with `X`. The GUI has a cache slider and a **Clear cache** button.

Goktave evicts the least recently played downloads when the budget is exceeded. If files remain, check that the process has write access to `~/.cache/goktave/audio/`.

## Lyrics are missing or out of sync

- Not every track has synced lyrics on lrclib.net.
- Cached `.lrc` files live beside the audio in `~/.cache/goktave/audio/`. Delete the `.lrc` file to refetch.
- In the GUI, use the `−0.5s` / `+0.5s` controls on the lyrics page.

## GUI does not start

- Install GTK 3 at runtime.
- Rebuild with CGO enabled:

```bash
CGO_ENABLED=1 go tool mygo build
```

- Try the CPU renderer (the default). If you set `MYGO_GPU=1`, unset it to rule out a GPU driver problem.
- The GUI and TUI cannot run together; close the other one.

## `goktave` launches the wrong app

The GUI installer creates `~/.local/bin/goktave`, which can shadow the TUI binary. Run the TUI by its full path, reorder `PATH`, or uninstall the GUI:

```bash
sh build/linux-amd64/install.sh --uninstall
```

## Reset everything

Quit Goktave, then:

```bash
rm ~/.config/goktave/goktave.db
rm ~/.config/goktave/queue.json
rm -rf ~/.cache/goktave/audio
```

The next launch recreates the database and cache directory. See [Configuration](/docs/configuration.html#reset-and-backup) for backup commands.
