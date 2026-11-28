package engine

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/config"
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/logger"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

// Recommender ranks provider candidates with local listening signals before
// they are allowed to become autoplay queue entries.
type Recommender interface {
	NextTracks(ctx context.Context, seed provider.Track, existingQueue []provider.Track, limit int) ([]provider.Track, error)
	RankCandidates(seed provider.Track, candidates []provider.Track, existingQueue []provider.Track, limit int) []provider.Track
}

type providerRecommender struct {
	db           *db.DB
	provider     provider.Provider
	weights      config.ScoringWeights
	now          func() time.Time
	scoreReasons map[string]string
}

type scoredTrack struct {
	track provider.Track
	score int
	rank  int
}

func newProviderRecommender(database *db.DB, prov provider.Provider, weights config.ScoringWeights) *providerRecommender {
	return &providerRecommender{
		db:       database,
		provider: prov,
		weights:  weights,
		now:      time.Now,
	}
}

func (r *providerRecommender) NextTracks(ctx context.Context, seed provider.Track, existingQueue []provider.Track, limit int) ([]provider.Track, error) {
	tracks, _, err := r.provider.GetUpNext(ctx, seed.VideoID)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return r.RankCandidates(seed, tracks, existingQueue, limit), nil
}

func (r *providerRecommender) RankCandidates(seed provider.Track, candidates []provider.Track, existingQueue []provider.Track, limit int) []provider.Track {
	if limit <= 0 {
		return nil
	}

	blocked := map[string]bool{seed.VideoID: true}
	for _, track := range existingQueue {
		blocked[track.VideoID] = true
	}

	recentlyPlayed := r.recentlyPlayed()
	likedTracks, likedArtists := r.likes()
	avoidedArtists := r.avoidedArtists()
	biases := r.trackBiases()

	// Batch-load stats for all candidates in one DB transaction.
	candidateIDs := make([]string, 0, len(candidates))
	for _, track := range candidates {
		if track.VideoID != "" {
			candidateIDs = append(candidateIDs, track.VideoID)
		}
	}
	allStats := r.db.GetTrackStatsBatch(candidateIDs)

	// Build artist frequency from seed + existing queue for streak detection.
	artistCount := make(map[string]int)
	if seed.Artist != "" {
		artistCount[seed.Artist]++
	}
	for _, track := range existingQueue {
		if track.Artist != "" {
			artistCount[track.Artist]++
		}
	}

	scored := make([]scoredTrack, 0, min(len(candidates), limit))
	seen := make(map[string]bool, len(candidates))
	reasons := make(map[string]string, len(candidates))

	for rank, track := range candidates {
		if track.VideoID == "" || blocked[track.VideoID] || seen[track.VideoID] {
			continue
		}
		seen[track.VideoID] = true

		score := 100 - rank
		var reasonParts []string

		if likedTracks[track.VideoID] {
			score += r.weights.LikedTrackBoost
			reasonParts = append(reasonParts, "liked track")
		}
		if track.Artist != "" && likedArtists[track.Artist] {
			score += r.weights.LikedArtistBoost
			reasonParts = append(reasonParts, "liked artist")
		}
		if dbTrack, err := r.db.GetTrack(track.VideoID); err == nil && dbTrack.LocalPath != "" {
			score += r.weights.CachedBoost
			reasonParts = append(reasonParts, "cached")
		}
		if stats, ok := allStats[track.VideoID]; ok {
			if stats.CompletionCount > 0 {
				score += r.weights.CompletedBoost
				reasonParts = append(reasonParts, "played before")
			}
			if stats.LastSkippedAt > 0 && r.now().Sub(time.Unix(stats.LastSkippedAt, 0)) < 24*time.Hour {
				score -= r.weights.RecentSkipPenalty
				reasonParts = append(reasonParts, "recently skipped")
			}
		}
		if lastPlayed, ok := recentlyPlayed[track.VideoID]; ok {
			age := r.now().Sub(lastPlayed)
			switch {
			case age < time.Hour:
				score -= r.weights.Played1hPenalty
				reasonParts = append(reasonParts, "played <1h ago")
			case age < 24*time.Hour:
				score -= r.weights.Played24hPenalty
				reasonParts = append(reasonParts, "played <24h ago")
			default:
				score -= r.weights.PlayedRecentPenalty
				reasonParts = append(reasonParts, "played recently")
			}
		}
		if seed.Artist != "" && track.Artist == seed.Artist {
			score -= r.weights.SameArtistPenalty
			reasonParts = append(reasonParts, "same artist as current")
		}
		if track.Artist != "" && avoidedArtists[track.Artist] {
			// Heavier than any positive signal: the listener said no.
			score -= 400
			reasonParts = append(reasonParts, "artist avoided")
		}
		if delta, ok := biases[track.VideoID]; ok && delta != 0 {
			score += delta
			if delta > 0 {
				reasonParts = append(reasonParts, "more like this")
			} else {
				reasonParts = append(reasonParts, "less like this")
			}
		}
		if track.Artist != "" && artistCount[track.Artist] >= 2 {
			score -= r.weights.ArtistStreakPenalty
			reasonParts = append(reasonParts, "artist streak")
		}

		// Artist familiarity: small boost for artists with many past plays.
		if track.Artist != "" {
			if artistStats, err := r.db.GetArtistStats(track.Artist); err == nil && artistStats.TotalPlays > 0 {
				bonus := min(artistStats.TotalPlays, 20)
				score += bonus
				reasonParts = append(reasonParts, "familiar artist")
			}
		}

		if len(reasonParts) == 0 {
			reasonParts = append(reasonParts, "new suggestion")
		}
		reasons[track.VideoID] = strings.Join(reasonParts, ", ")

		logger.L.Debug("recommender: scored candidate",
			"video_id", track.VideoID, "final_score", score, "reason", reasons[track.VideoID])
		scored = append(scored, scoredTrack{track: track, score: score, rank: rank})
	}

	r.scoreReasons = reasons

	slices.SortFunc(scored, func(a, b scoredTrack) int {
		if byScore := cmp.Compare(b.score, a.score); byScore != 0 {
			return byScore
		}
		return cmp.Compare(a.rank, b.rank)
	})

	tracks := make([]provider.Track, 0, min(len(scored), limit))
	for _, item := range scored {
		if len(tracks) == limit {
			break
		}
		tracks = append(tracks, item.track)
	}
	return tracks
}

func (r *providerRecommender) avoidedArtists() map[string]bool {
	artists := make(map[string]bool)
	_ = r.db.GetState(stateAvoidArtists, &artists)
	return artists
}

func (r *providerRecommender) trackBiases() map[string]int {
	bias := make(map[string]int)
	_ = r.db.GetState(stateTrackBias, &bias)
	return bias
}

func (r *providerRecommender) recentlyPlayed() map[string]time.Time {
	recent := make(map[string]time.Time)
	events, err := r.db.GetPlaybackEvents(100)
	if err != nil {
		return recent
	}
	for _, event := range events {
		if event.EndedAt > 0 {
			t := time.Unix(event.EndedAt, 0)
			if existing, ok := recent[event.VideoID]; !ok || t.After(existing) {
				recent[event.VideoID] = t
			}
		}
	}
	return recent
}

func (r *providerRecommender) likes() (map[string]bool, map[string]bool) {
	likedTracks := make(map[string]bool)
	likedArtists := make(map[string]bool)

	tracks, err := r.db.GetLikedTracks()
	if err != nil {
		return likedTracks, likedArtists
	}
	for _, track := range tracks {
		likedTracks[track.VideoID] = true
		if track.Artist != "" {
			likedArtists[track.Artist] = true
		}
	}
	return likedTracks, likedArtists
}

// GetLastScoreReasons returns the human-readable scoring reasons from the most
// recent RankCandidates call, keyed by video ID.
func (r *providerRecommender) GetLastScoreReasons() map[string]string {
	if r.scoreReasons == nil {
		return nil
	}
	copy := make(map[string]string, len(r.scoreReasons))
	for k, v := range r.scoreReasons {
		copy[k] = v
	}
	return copy
}
