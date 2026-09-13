package provider

import (
	"context"
	"errors"
)

// ErrRateLimited is returned when the upstream API returns HTTP 429.
var ErrRateLimited = errors.New("rate limited by yt")

// Track represents a single audio track with its metadata.
type Track struct {
	VideoID 	string
	Title		string
	Artist 		string
	Album		string
	Duration 	int
	ThumbURL    string
	ThumbASCII  string
	ThumbWidth  int
	LocalPath   string
	LastPlayed  int64 // Unix timestamp
}

// Provider defines the contract for fetching tracks and metadata from a music service.
type Provider interface {
	Search(ctx context.Context, query string) ([]Track, error)
	GetSuggestions(ctx context.Context, input string) ([]string, error)
	GetUpNext(ctx context.Context, videoID string) ([]Track, string, error)
	GetLyrics(ctx context.Context, browseID string) (string, error)
}
