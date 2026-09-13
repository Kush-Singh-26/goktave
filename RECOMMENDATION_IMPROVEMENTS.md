# Recommendation and Auto-Queue Improvements

## Current Behavior

Goktave currently relies on YouTube Music radio results for automatic playback continuation.

- `internal/engine/queue.go` fills an empty queue by calling `provider.GetUpNext(currentTrack.VideoID)`.
- `internal/engine/playback.go` also fetches Up Next in the background when playback starts and fills the queue if it is empty.
- `internal/provider/ytmusic_playback.go` uses YouTube Music's `next` endpoint with the `RDAMVM` radio playlist for the current video.
- Local user signals are limited to history, likes, playlists, and cached/downloaded tracks.

This produces useful provider-radio playback, but it does not yet learn much from how the user actually listens.

## Main Goal

Build a lightweight local recommendation layer that ranks provider candidates using local listening behavior before they enter the queue.

The first version should not require machine learning infrastructure. A deterministic scoring system using history, likes, skips, completion rate, recency, and artist repetition should be enough to make the next song feel more personal.

## Proposed Architecture

Introduce a recommender between the queue and provider layers:

```go
type Recommender interface {
    NextTracks(ctx context.Context, seed provider.Track, limit int) ([]provider.Track, error)
}
```

The recommender should:

1. Ask the provider for candidates.
2. Load local user signals from the database.
3. Score and reorder candidates.
4. Filter bad candidates.
5. Return a queue-ready list.

The engine should no longer append raw `GetUpNext` results directly. `Next()` and the playback background Up Next fetch should go through the recommender.

## Listening Events

Add a dedicated playback event model instead of relying only on history.

Suggested fields:

```go
type PlaybackEvent struct {
    ID              string
    VideoID         string
    StartedAt       int64
    EndedAt         int64
    PlayedSeconds   int
    DurationSeconds int
    CompletionRatio float64
    Source          string
    EndReason       string
}
```

Suggested `Source` values:

- `search`
- `queue`
- `radio`
- `playlist`
- `history`
- `liked`
- `manual`

Suggested `EndReason` values:

- `completed`
- `manual_skip`
- `previous`
- `stop`
- `playback_error`
- `seek_restart`

These events make it possible to distinguish a song the user finished from one they skipped after a few seconds.

## Track Affinity Stats

Maintain derived per-track stats so recommendation scoring does not need to scan the whole event log every time.

Suggested fields:

```go
type TrackStats struct {
    VideoID          string
    PlayCount        int
    CompletionCount  int
    SkipCount        int
    LastPlayedAt     int64
    LastSkippedAt    int64
    TotalPlayedSecs  int
    AvgCompletion    float64
}
```

These stats can be updated whenever a playback event is finalized.

## Candidate Scoring

Start with a simple weighted score:

```text
score =
  provider_rank_score
  + liked_track_boost
  + liked_artist_boost
  + completed_before_boost
  + cached_track_boost
  - recent_play_penalty
  - recent_skip_penalty
  - same_artist_streak_penalty
  - duplicate_queue_penalty
```

Suggested initial weights:

| Signal | Weight |
| --- | ---: |
| Provider rank | `100 - rank` |
| Liked track | `+80` |
| Liked artist | `+35` |
| Completed before | `+20` |
| Downloaded/cached | `+10` |
| Played in last hour | `-100` |
| Played in last day | `-35` |
| Skipped in last day | `-75` |
| Same artist as current track | `-20` |
| Same artist appears in last 2 tracks | `-50` |
| Already in queue | `-1000` |

The exact weights should be tuned after real use.

## Better Next Song Behavior

When the user presses next and the queue is empty:

1. Snapshot the current track ID.
2. Release the engine lock.
3. Ask the recommender for candidates.
4. Reacquire the lock.
5. Verify the current track is still the same.
6. Append ranked candidates.
7. Play the first ranked candidate.

This avoids stale radio results from a previous track being added after the user has already moved on.

## Smart Shuffle

Replace pure random shuffle with a smart shuffle mode.

Smart shuffle should:

- avoid same artist back-to-back
- avoid repeated albums when album metadata is available
- avoid recently played tracks
- spread liked tracks through the queue
- keep downloaded tracks available as fallback when network quality is poor

Pure random shuffle can remain as a separate mode.

## User Feedback Controls

Add direct preference actions:

- `More like this`
- `Less like this`
- `Do not play this again`
- `Start radio from this`
- `Prefer this artist`
- `Avoid this artist for now`

These can map to lightweight preference records without requiring account sync.

## Recommendation Modes

Add optional modes for different listening contexts:

- `Familiar`: prefer liked, completed, and replayed tracks.
- `Discover`: prefer new provider candidates with lower recency overlap.
- `Balanced`: mix familiar and new tracks.
- `Cache-friendly`: prefer downloaded or already cached tracks.

Mode can be a config setting first, then later a TUI toggle.

## Data Model Changes

Recommended new database buckets:

- `playback_events`
- `track_stats`
- `artist_stats`
- `recommendation_preferences`

Possible preference records:

```go
type RecommendationPreference struct {
    Key       string
    Kind      string
    Value     int
    CreatedAt int64
    ExpiresAt int64
}
```

Example `Kind` values:

- `track_boost`
- `track_block`
- `artist_boost`
- `artist_penalty`
- `artist_temporary_block`

## Implementation Phases

### Phase 1: Safety and Structure

- [x] Add stale-current-track guard to `queue.go` after recommendation fetch.
- [x] Extract raw Up Next queue filling behind a recommender interface.
- [x] Add tests for stale Up Next responses.
- Add tests for empty queue auto-fill behavior.

### Phase 2: Playback Events

- [x] Add `PlaybackEvent` model and DB bucket.
- [x] Record playback start time, end time, played seconds, and end reason.
- [x] Update track stats after each event.
- [x] Add tests for completion vs skip classification.

### Phase 3: Local Candidate Scoring

- [x] Add `internal/recommender` or `internal/engine/recommender.go`.
- [x] Implement initial deterministic candidate scoring.
- [x] Penalize duplicates and recent plays.
- [x] Penalize recent skips.
- [x] Boost liked tracks and liked artists.
- [x] Boost completed tracks.
- [x] Route `Next()` through the recommender.

### Phase 4: Smart Queue Controls

- [x] Add smart shuffle that avoids same-artist back-to-back and spreads liked tracks.
- Add recommendation mode config.
- Add TUI controls for more/less like this.
- Persist lightweight user preferences.
- Display why a track was recommended when useful for debugging.

### Phase 5: Tuning and Observability

- [x] Add debug logs with score components.
- Add a command or debug screen to inspect track stats.
- Tune scoring weights based on real listening sessions.
- Add safeguards for provider rate limits and empty candidate sets.

## Testing Plan

Unit tests:

- [x] scoring rank order
- [x] duplicate filtering
- [x] recent play penalty
- [x] recent skip penalty
- [x] liked artist boost
- [x] completed track boost
- [x] stale Up Next response guard
- [x] smart shuffle artist spacing

Integration tests:

- [x] empty queue uses recommender
- manual queue order remains respected
- [x] playback completion records event
- [x] manual skip records skip-like event
- [x] recommender falls back gracefully when provider fails

## Non-Goals for the First Version

- No remote user profile sync.
- No collaborative filtering across users.
- No heavyweight ML model.
- No dependency on private YouTube Music account data.
- No background crawling of provider recommendations.

## Practical First PR

The smallest useful PR should:

1. [x] Add the stale Up Next guard in `queue.go`.
2. [x] Add a `Recommender` interface with a default provider-backed implementation.
3. [x] Move raw `GetUpNext` queue fill behind that interface.
4. [x] Add candidate dedupe and recently played filtering.
5. [x] Add focused tests for the new queue behavior.

That creates the right extension point without changing too much behavior at once.
