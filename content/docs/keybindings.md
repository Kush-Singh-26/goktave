---
title: "Keybindings"
weight: 50
description: "Every TUI shortcut and the native GUI equivalents."
---

Keys are shown without modifiers unless stated. On the TUI, `j` / `k` and the arrow keys both navigate lists.

## Global

| Key | Action |
|---|---|
| <kbd>1</kbd> | Results tab |
| <kbd>2</kbd> | Lyrics tab |
| <kbd>3</kbd> | Playlists tab |
| <kbd>4</kbd> | Liked tab |
| <kbd>5</kbd> | History tab |
| <kbd>6</kbd> | Downloads tab |
| <kbd>7</kbd> | Settings tab |
| <kbd>tab</kbd> | Cycle focus: search → queue → content |
| <kbd>?</kbd> | Toggle the full help overlay |
| <kbd>~</kbd> | Toggle the debug overlay |
| <kbd>ctrl</kbd>+<kbd>c</kbd> | Quit |

## Search

| Key | Action |
|---|---|
| <kbd>s</kbd> / <kbd>/</kbd> | Focus the search bar |
| <kbd>up</kbd> / <kbd>down</kbd> | Move through suggestions |
| <kbd>tab</kbd> | Complete the highlighted suggestion |
| <kbd>enter</kbd> | Run the search (uses the highlighted suggestion if any) |
| <kbd>esc</kbd> | Leave search and return focus to the results |

## Playback

| Key | Action |
|---|---|
| <kbd>space</kbd> | Play / pause |
| <kbd>n</kbd> | Next track |
| <kbd>z</kbd> | Previous track |
| <kbd>left</kbd> / <kbd>,</kbd> / <kbd>h</kbd> | Seek back 5 seconds |
| <kbd>right</kbd> / <kbd>.</kbd> | Seek forward 5 seconds |
| <kbd>[</kbd> | Volume down 5% |
| <kbd>]</kbd> | Volume up 5% |
| <kbd>l</kbd> | Like / unlike the selected or current track |
| <kbd>d</kbd> | Download the selected track |

## Queue

| Key | Action |
|---|---|
| <kbd>q</kbd> | Focus the queue |
| <kbd>up</kbd> / <kbd>k</kbd> | Move up |
| <kbd>down</kbd> / <kbd>j</kbd> | Move down |
| <kbd>enter</kbd> | Play the selected queue entry |
| <kbd>K</kbd> | Move the entry up |
| <kbd>J</kbd> | Move the entry down |
| <kbd>x</kbd> | Remove the selected entry |
| <kbd>c</kbd> | Clear the queue |
| <kbd>a</kbd> | Add the selected track to the queue |
| <kbd>S</kbd> | Smart shuffle the queue |
| <kbd>M</kbd> | Cycle recommendation mode |

## Library

These work on the Results, Playlists, Liked, History, and Downloads tabs where applicable.

| Key | Action |
|---|---|
| <kbd>up</kbd> / <kbd>k</kbd>, <kbd>down</kbd> / <kbd>j</kbd> | Navigate |
| <kbd>enter</kbd> | Play the selected track, or open a playlist |
| <kbd>P</kbd> | Play the playlist / play all visible tracks |
| <kbd>p</kbd> | Add the selected track to a playlist |
| <kbd>C</kbd> | Create a playlist |
| <kbd>D</kbd> | Delete the selected playlist (playlist list only) |
| <kbd>x</kbd> | Remove a track from a playlist, or delete a download |
| <kbd>l</kbd> | Like / unlike |
| <kbd>d</kbd> | Download |
| <kbd>a</kbd> | Add to the queue |

## Settings

| Key | Action |
|---|---|
| <kbd>up</kbd> / <kbd>k</kbd>, <kbd>down</kbd> / <kbd>j</kbd> | Move between rows |
| <kbd>left</kbd> | Previous theme / accent / visualizer mode |
| <kbd>right</kbd> / <kbd>enter</kbd> | Next theme / accent / visualizer mode |
| <kbd>+</kbd> / <kbd>=</kbd> | Increase the cache limit (Cache Limit row) |
| <kbd>-</kbd> / <kbd>_</kbd> | Decrease the cache limit (Cache Limit row) |
| <kbd>X</kbd> | Clear the download cache |

{{< callout type="note" title="Global keys" >}}
The theme, accent, and visualizer rows respond to `left` / `right` / `enter`. Global playback keys still work while Settings is open.
{{< /callout >}}

## Native GUI

These shortcuts are registered on the main window.

| Key | Action |
|---|---|
| <kbd>space</kbd> | Play / pause |
| <kbd>left</kbd> / <kbd>right</kbd> | Seek back / forward 10 seconds |
| <kbd>n</kbd> | Next track |
| <kbd>p</kbd> | Previous track |
| <kbd>/</kbd> or <kbd>s</kbd> | Focus search |
| <kbd>q</kbd> | Open the queue |
| <kbd>l</kbd> | Open liked tracks |
| <kbd>h</kbd> | Open history |
| <kbd>d</kbd> | Open downloads |

The GUI also has clickable transport controls, a sidebar, sliders for volume and cache limit, and a settings page. See [Native GUI](/docs/gui.html).
