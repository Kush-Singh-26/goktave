---
title: "Getting Started"
weight: 10
description: "Prerequisites and running Goktave for the first time."
---

## Prerequisites

- **Go 1.26.2+** with a C compiler (oto uses CGO for audio output)
- **ffmpeg** — audio decoding and PCM streaming
- **yt-dlp** — YouTube stream URL extraction

### Install on Fedora

```bash
sudo dnf install ffmpeg
pip install yt-dlp
```

### Install on Ubuntu/Debian

```bash
sudo apt install ffmpeg
pip install yt-dlp
```

### Install yt-dlp (standalone)

```bash
sudo curl -L https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp
sudo chmod +x /usr/local/bin/yt-dlp
```

## Build and Run

```bash
git clone https://github.com/Kush-Singh-26/goktave
cd goktave
go build -o goktave ./cmd/goktave
./goktave
```

## First Use

1. Press `s` or `/` to focus the search bar
2. Type a song or artist name and press Enter
3. Press `Enter` on a result to play it
4. Press `space` to play/pause, `n` for next, `z` for previous
5. Press `?` to see all keybindings
