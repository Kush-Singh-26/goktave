---
title: "Configuration"
weight: 30
description: "Configure Goktave to your preferences."
---

## Config Location

Goktave stores its configuration in the platform-specific config directory:

- **Linux**: `~/.config/goktave/`
- **macOS**: `~/Library/Application Support/goktave/`
- **Windows**: `%APPDATA%/goktave/`

## Settings

Change settings from the Settings tab (press `7`):

- **Theme** — Switch between Terracotta, Catppuccin Mocha, Nord, and Everforest
- **Volume** — Adjust playback volume

## Persistent Data

The following data is stored in the bbolt database and persists across sessions:

- Liked tracks
- Playback history
- Custom playlists
- Downloaded tracks
- Last playback state (resumes where you left off)
