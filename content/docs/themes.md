---
title: "Themes"
weight: 60
description: "The eleven built-in themes, accent presets, and visualizer modes."
---

Goktave ships with **11 themes** and a separate accent override. Themes change the entire palette; the accent override recolors the primary highlight while keeping the theme's backgrounds and text.

## Built-in themes

| Theme | Character |
|---|---|
| **Terracotta** | Default. Near-black warm browns with a burnt-orange accent. |
| **Catppuccin Mocha** | Soft pastel dark theme with mauve and pink accents. |
| **Nord** | Arctic blue-greys with frost accents. |
| **Everforest** | Muted forest greens and warm parchment text. |
| **Dracula** | Purple and pink on a dark violet background. |
| **Gruvbox Dark** | Retro warm browns with orange and yellow accents. |
| **Tokyo Night** | Deep navy with a bright blue accent. |
| **Rose Pine** | Dusty rose, iris, and moon tones. |
| **Spotify Premium** | Black and charcoal with Spotify green. |
| **Cyberpunk Neon** | Near-black with neon pink and cyan. |
| **Retro Tape** | Light Solarized paper with tape-orange accents. |

## Switch themes in the TUI

1. Press `7` to open Settings.
2. Move to **UI Theme**.
3. Press `left` or `right` (or `enter`) to cycle.
4. Press `enter` on **Accent Color** to cycle accent presets.

Changes apply immediately and persist in the database.

## Switch themes in the GUI

Open **Settings → Appearance** and use the **Theme** and **Accent** selectors. The GUI also has a **Colour accents from the current artwork** checkbox; when enabled, the accent follows the dominant color of the current album art.

## Accent presets

The preset list starts with the theme default, then these colors:

| Preset | Hex |
|---|---|
| Terracotta | `#C84B2F` |
| Mauve | `#cba6f7` |
| Frost | `#88c0d0` |
| Forest | `#a7c080` |
| Pink | `#ff79c6` |
| Blue | `#7aa2f7` |
| Orange | `#d65d0e` |
| Amber | `#f59e0b` |
| Emerald | `#10b981` |
| Rose | `#f43f5e` |
| Spotify | `#1DB954` |
| Neon | `#FF007F` |
| Tape | `#CB4B16` |

Choosing the empty preset restores the theme's own accent.

## Visualizer modes

The FFT visualizer has four color modes:

| Mode | Colours |
|---|---|
| **Theme Gradient** | Interpolates across the theme's four-color spectrum. |
| **Accent Solid** | Uses the active accent for every bar. |
| **Rainbow** | Cycles hue across the bars. |
| **Dual Color** | Splits the bars between two accent shades. |

Change it in the TUI's Settings tab or the GUI's **Visualizer** segmented control.

## Where themes are defined

Themes live in `internal/ui/palette.go` as a `Themes` slice. Each entry defines backgrounds, foregrounds, borders, accents, semantic colors, and a four-color spectrum used by gradients and the visualizer. Adding a theme is a single struct entry; see [Development](/docs/development.html#adding-a-theme).
