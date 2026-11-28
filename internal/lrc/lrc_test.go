package lrc

import (
	"testing"
	"time"
)

func TestParseAndActive(t *testing.T) {
	lines := Parse("[00:01.50]first\n[00:05.00]second\n[00:12.25]third")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	if lines[0].Time != 1500*time.Millisecond || lines[0].Text != "first" {
		t.Fatalf("line 0 = %+v", lines[0])
	}
	if lines[2].Time != 12250*time.Millisecond {
		t.Fatalf("line 2 time = %v", lines[2].Time)
	}
	if got := Active(lines, 0); got != -1 {
		t.Fatalf("Active at 0 = %d, want -1", got)
	}
	if got := Active(lines, 2*time.Second); got != 0 {
		t.Fatalf("Active at 2s = %d, want 0", got)
	}
	if got := Active(lines, 6*time.Second); got != 1 {
		t.Fatalf("Active at 6s = %d, want 1", got)
	}
	if got := Active(lines, time.Hour); got != 2 {
		t.Fatalf("Active at 1h = %d, want 2", got)
	}
}
