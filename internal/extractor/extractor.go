package extractor

import "context"

// StreamInfo holds the raw audio URL extracted by yt-dlp plus the
// source codec metadata (used for the quality badge in the UI).
type StreamInfo struct {
	URL string
	// ACodec is the yt-dlp audio codec (e.g. "opus", "mp4a").
	ACodec string
	// ABR is the average audio bitrate in kbps (0 if unknown).
	ABR float64
	// Ext is the container ext (e.g. "webm", "m4a").
	Ext string
}

// Extractor defines the contract for resolving playable audio streams.
type Extractor interface {
	Extract(ctx context.Context, videoID string) (*StreamInfo, error)
	// Invalidate drops any cached stream URL for the given video so the
	// next Extract call resolves a fresh one.
	Invalidate(videoID string)
}
