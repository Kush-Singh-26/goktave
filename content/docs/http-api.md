---
title: "HTTP API"
weight: 80
description: "Control a headless Goktave instance over local HTTP."
---

`goktave --serve` runs the engine without the TUI and exposes a JSON API. It is useful for scripts, remote controls, and desktop widgets.

```bash
goktave --serve
# GOKTAVE_READY 127.0.0.1:7373
```

Change the listen address with `--addr`:

```bash
goktave --serve --addr 0.0.0.0:7373
```

{{< callout type="warning" title="No authentication" >}}
The API has **no authentication**. Keep it on `127.0.0.1` unless you put a reverse proxy with auth in front of it. Binding to `0.0.0.0` exposes playback and your library to anyone who can reach the port.
{{< /callout >}}

The process prints `GOKTAVE_READY <address>` to stdout once it is listening, which is convenient for launchers and tests. MPRIS2 also starts in serve mode.

## Endpoints

### State and search

| Method | Path | Parameters |
|---|---|---|
| `GET` | `/state` | — |
| `GET` | `/search` | `q` |
| `GET` | `/suggestions` | `q` |
| `GET` | `/lyrics` | — |
| `GET` | `/visualizer` | `n` (1–256, default 48) |

`/state` returns the playback state, current track, position in seconds, volume, queue, liked flag, and whether a preload is running.

### Playback

| Method | Path | Parameters |
|---|---|---|
| `POST` | `/play` | JSON `Track` body |
| `POST` | `/play/tracks` | JSON array of tracks |
| `POST` | `/next` | — |
| `POST` | `/prev` | — |
| `POST` | `/stop` | — |
| `POST` | `/toggle-pause` | — |
| `POST` | `/seek` | `sec` (float, relative) |
| `POST` | `/volume` | `v` (float, 0–2) |
| `POST` | `/preload` | — |

### Queue

| Method | Path | Parameters |
|---|---|---|
| `POST` | `/queue/add` | JSON `Track` body |
| `POST` | `/queue/play` | `index` |
| `POST` | `/queue/remove` | `index` |
| `POST` | `/queue/move` | `from`, `to` |
| `POST` | `/queue/clear` | — |
| `POST` | `/queue/shuffle` | — |

### Library

| Method | Path | Parameters |
|---|---|---|
| `POST` | `/like` | `id` |
| `GET` | `/likes` | — |
| `GET` | `/history` | `limit` (default 50) |
| `POST` | `/download` | JSON `Track` body |

### Playlists

| Method | Path | Parameters |
|---|---|---|
| `GET` | `/playlists` | — |
| `POST` | `/playlists` | `name` |
| `DELETE` | `/playlists` | `name` |
| `GET` | `/playlist/tracks` | `name` |
| `POST` | `/playlist/add` | `name`, `id` |
| `POST` | `/playlist/remove` | `name`, `id` |
| `POST` | `/playlist/play` | `name` |

Successful mutations return `{"ok":true}`; `/like` returns `{"liked":true|false}`. Errors return HTTP 400 with `{"error":"..."}`.

## Examples

Check what is playing:

```bash
curl -s http://127.0.0.1:7373/state | jq '{state, title: .track.title, position_sec, volume}'
```

Search:

```bash
curl -s 'http://127.0.0.1:7373/search?q=boards+of+canada' | jq '.[0]'
```

Play the first result (the search response is a track array):

```bash
curl -s 'http://127.0.0.1:7373/search?q=roygbiv' \
  | jq '.[0]' \
  | curl -s -X POST http://127.0.0.1:7373/play \
      -H 'Content-Type: application/json' --data-binary @-
```

Queue it instead:

```bash
curl -s -X POST http://127.0.0.1:7373/queue/add \
  -H 'Content-Type: application/json' \
  --data '{"video_id":"...","title":"...","artist":"..."}'
```

Transport and volume:

```bash
curl -s -X POST http://127.0.0.1:7373/toggle-pause
curl -s -X POST 'http://127.0.0.1:7373/seek?sec=10'
curl -s -X POST 'http://127.0.0.1:7373/volume?v=0.8'
```

Playlists:

```bash
curl -s -X POST 'http://127.0.0.1:7373/playlists?name=Focus'
curl -s -X POST 'http://127.0.0.1:7373/playlist/add?name=Focus&id=VIDEO_ID'
curl -s -X POST 'http://127.0.0.1:7373/playlist/play?name=Focus'
```

## Notes

- `Track` bodies use the JSON shape returned by `/search`. The important fields are `video_id`, `title`, `artist`, `duration`, and `thumbnail`.
- `/seek` is **relative**: `sec=10` moves forward ten seconds, `sec=-5` moves back five.
- `/volume` accepts `0`–`2`, where `1` is 100%.
- The server shares the database with the TUI and GUI. Do not run `--serve` while another Goktave process is open.
