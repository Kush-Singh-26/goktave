package gui

import "testing"

func TestThumbAt(t *testing.T) {
	tests := []struct {
		url  string
		px   int
		want string
	}{
		{
			"https://lh3.googleusercontent.com/abc=w544-h544-l90-rj",
			120,
			"https://lh3.googleusercontent.com/abc=w120-h120-l90-rj",
		},
		{
			"https://yt3.googleusercontent.com/xyz=w120-h120-l90-rj",
			544,
			"https://yt3.googleusercontent.com/xyz=w544-h544-l90-rj",
		},
		{
			"https://example.com/cover.jpg",
			120,
			"https://example.com/cover.jpg",
		},
		{"", 120, ""},
	}
	for _, tt := range tests {
		if got := thumbAt(tt.url, tt.px); got != tt.want {
			t.Errorf("thumbAt(%q, %d) = %q, want %q", tt.url, tt.px, got, tt.want)
		}
	}
}
