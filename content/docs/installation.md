---
title: "Installation"
weight: 20
description: "Build from source and install system dependencies."
---

## System Dependencies

Goktave requires these external tools at runtime:

| Tool | Purpose | Required |
|------|---------|----------|
| **ffmpeg** | Audio decoding, PCM streaming and album art processing | Yes |
| **yt-dlp** | YouTube stream URL extraction | Yes |

> **Note:** Keep yt-dlp up to date (`pip install -U yt-dlp`). YouTube frequently changes its stream URL requirements, and outdated yt-dlp versions cause playback failures. If your yt-dlp lives outside `PATH`, point goktave at it with the `YTDLP_PATH` environment variable.

## Building from Source

```bash
git clone https://github.com/Kush-Singh-26/goktave
cd goktave
go build -o goktave ./cmd/goktave
```

This produces a `goktave` binary in the project root.

## Installing to PATH

```bash
go install github.com/Kush-Singh-26/goktave/cmd/goktave@latest
```

This places the binary in `$GOPATH/bin` (usually `~/go/bin`).

## Database

Goktave stores data in a bbolt database. On first run, the database is created automatically in the config directory. No manual setup required.
