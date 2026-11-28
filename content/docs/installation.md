---
title: "Installation"
weight: 20
description: "System packages, source builds, the native GUI, and removal."
---

## Runtime dependencies

Goktave shells out to two external programs:

| Tool | Purpose | Required |
|---|---|---|
| **ffmpeg** | Audio decoding, PCM streaming, album art processing | Yes |
| **yt-dlp** | YouTube stream URL extraction | Yes |

Keep `yt-dlp` up to date. YouTube changes stream requirements often, and an old `yt-dlp` is the most common cause of playback failures.

```bash
pip install -U yt-dlp
```

If `yt-dlp` is not on `PATH`, point Goktave at it:

```bash
YTDLP_PATH=/opt/yt-dlp/yt-dlp goktave
```

## Build the TUI from source

```bash
git clone https://github.com/Kush-Singh-26/goktave
cd goktave
go build -o goktave ./cmd/goktave
```

Requirements:

- Go **1.27.3** or newer. With an older Go, `GOTOOLCHAIN=auto` downloads the needed toolchain.
- A C compiler. The `oto` audio library uses CGO.

Install the binary somewhere on your `PATH`:

```bash
install -Dm755 goktave ~/.local/bin/goktave
```

Or install directly with Go:

```bash
CGO_ENABLED=1 go install github.com/Kush-Singh-26/goktave/cmd/goktave@latest
```

## Build and install the native GUI

The GUI is a separate binary built with [MyGo](https://github.com/egoist/mygo). It needs **GTK 3** at runtime.

```bash
go run ./cmd/goktave-gui          # development run
CGO_ENABLED=1 go tool mygo build  # package into build/<platform>/
sh build/linux-amd64/install.sh   # install for the current user
```

`CGO_ENABLED=1` matters: `mygo build` disables CGO by default, and the audio backend needs it.

The install script places:

| Path | Contents |
|---|---|
| `~/.local/goktave.app/` | Application bundle |
| `~/.local/bin/goktave` | Launcher command |
| `~/.local/share/applications/goktave.desktop` | Desktop menu entry |

Because the GUI installs a command named `goktave`, it can shadow the TUI binary when `~/.local/bin` comes first on `PATH`.

Remove it with:

```bash
sh build/linux-amd64/install.sh --uninstall
```

This leaves your settings and data in place.

## Verify the install

```bash
goktave --help
ffmpeg -version
yt-dlp --version
```

Start the TUI with `goktave`. Start the headless API with `goktave --serve` (see [HTTP API](/docs/http-api.html)).

## Data and cache paths

| Path | Contents |
|---|---|
| `~/.config/goktave/goktave.db` | Database: likes, history, playlists, settings, stats |
| `~/.config/goktave/queue.json` | Queue snapshot |
| `~/.config/goktave/goktave.log` | JSON log file |
| `~/.cache/goktave/audio/` | Downloaded audio and lyrics |

On non-Linux systems these follow `os.UserConfigDir` / `os.UserCacheDir`. Deleting the database resets the app; see [Configuration](/docs/configuration.html#reset-and-backup).

## Updating

- **TUI from source:** `git pull`, then rebuild with `go build -o goktave ./cmd/goktave`.
- **TUI via Go:** rerun `CGO_ENABLED=1 go install ...@latest`.
- **GUI:** rebuild and rerun the install script.
- **yt-dlp:** update it independently with `pip install -U yt-dlp`.

{{< callout type="warning" title="One writer at a time" >}}
Do not run the TUI and the GUI at the same time. They share one bbolt database, and bbolt allows a single writer. The second process will wait or fail.
{{< /callout >}}
