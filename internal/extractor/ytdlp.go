package extractor

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/config"
)

// YtDlpExtractor implements the Extractor interface using the yt-dlp binary.
type YtDlpExtractor struct {
	cfg *config.Config
}

// New creates a new YtDlpExtractor. 
func New(cfg *config.Config) *YtDlpExtractor {
	return &YtDlpExtractor{
		cfg: cfg,
	}
}

// Invalidate is a no-op for the yt-dlp extractor (no cache to drop).
func (e *YtDlpExtractor) Invalidate(_ string) {}

// Extract resolves a playable stream URL for the given video ID using yt-dlp.
func (e *YtDlpExtractor) Extract(ctx context.Context, videoID string) (*StreamInfo, error) {
	// Give yt-dlp a strict 15-second deadline to find the URL, but also respect the parent context
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, e.cfg.YtDlpPath,
		"--no-playlist",
		"--quiet",
		"--no-warnings",
		"--format", "bestaudio[ext=webm]/bestaudio[ext=m4a]/bestaudio/best",
		"--print", "%(url)s\n%(acodec)s\n%(abr)s\n%(ext)s",
		"https://youtube.com/watch?v="+videoID,
	)

	// Capture stderr to surface helpful errors (like "Video unavailable")
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, errors.New("yt-dlp timeout: took longer than 15 seconds")
		}
		
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("yt-dlp failed: %s", msg)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return parseStreamInfo(lines)
}

// parseStreamInfo splits yt-dlp --print output (url, acodec, abr, ext).
// Metadata lines are best-effort: NA/unparseable values stay zero.
func parseStreamInfo(lines []string) (*StreamInfo, error) {
	if len(lines) == 0 {
		return nil, errors.New("yt-dlp returned an empty or invalid URL")
	}
	url := strings.TrimSpace(lines[0])
	if url == "" || !strings.HasPrefix(url, "http") {
		return nil, errors.New("yt-dlp returned an empty or invalid URL")
	}

	// ponytail: naive line split, structured --print-to-file if yt-dlp changes layout
	info := &StreamInfo{URL: url}
	if len(lines) > 1 {
		info.ACodec = strings.TrimSpace(lines[1])
	}
	if len(lines) > 2 {
		if abr, err := strconv.ParseFloat(strings.TrimSpace(lines[2]), 64); err == nil {
			info.ABR = abr
		}
	}
	if len(lines) > 3 {
		info.Ext = strings.TrimSpace(lines[3])
	}

	return info, nil
}