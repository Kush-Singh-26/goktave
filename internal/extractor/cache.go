package extractor

import (
	"context"
	"sync"
	"time"
)

type cacheEntry struct {
	info      *StreamInfo
	expiresAt time.Time
}

// CachedExtractor wraps another Extractor and caches results with a TTL.
type CachedExtractor struct {
	underlying Extractor
	cache      map[string]cacheEntry
	mu         sync.RWMutex
	ttl        time.Duration
}

// NewCachedExtractor creates a CachedExtractor that wraps the given Extractor
// with entries expiring after the specified TTL.
func NewCachedExtractor(underlying Extractor, ttl time.Duration) *CachedExtractor {
	return &CachedExtractor{
		underlying: underlying,
		cache:      make(map[string]cacheEntry),
		ttl:        ttl,
	}
}

// Invalidate drops the cached stream URL for the given video.
func (e *CachedExtractor) Invalidate(videoID string) {
	e.mu.Lock()
	delete(e.cache, videoID)
	e.mu.Unlock()
}

// Extract returns a cached stream URL if available, otherwise delegates to the
// underlying extractor and caches the result.
func (e *CachedExtractor) Extract(ctx context.Context, videoID string) (*StreamInfo, error) {
	e.mu.RLock()
	entry, ok := e.cache[videoID]
	e.mu.RUnlock()

	if ok && time.Now().Before(entry.expiresAt) {
		return entry.info, nil
	}

	info, err := e.underlying.Extract(ctx, videoID)
	if err != nil {
		return nil, err
	}

	e.mu.Lock()
	e.cache[videoID] = cacheEntry{
		info:      info,
		expiresAt: time.Now().Add(e.ttl),
	}
	e.mu.Unlock()

	return info, nil
}
