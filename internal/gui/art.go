package gui

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sync"
	"time"

	ui "github.com/egoist/mygo/ui"
)

// Artwork sizes in pixels: rows draw at 52 DIP at most, Now Playing at 280.
const (
	artSmall = 120
	artLarge = 544
)

// thumbSize matches the size suffix of a Google image CDN URL, as in
// "=w544-h544-l90-rj".
var thumbSize = regexp.MustCompile(`=w\d+-h\d+`)

// thumbAt asks the CDN for a px×px image, so a row does not keep a full-size
// cover in memory; URLs without a size suffix are left alone.
func thumbAt(url string, px int) string {
	if !thumbSize.MatchString(url) {
		return url
	}
	return thumbSize.ReplaceAllString(url, fmt.Sprintf("=w%d-h%d", px, px))
}

type artCache struct {
	mu      sync.Mutex
	client  *http.Client
	bitmaps map[string]*ui.Bitmap
	colors  map[string]string
	pending map[string]bool
	post    func(func())
}

func newArtCache(post func(func())) *artCache {
	return &artCache{
		client:  &http.Client{Timeout: 15 * time.Second},
		bitmaps: make(map[string]*ui.Bitmap),
		colors:  make(map[string]string),
		pending: make(map[string]bool),
		post:    post,
	}
}

// color returns the accent colour sampled from the artwork, or "" while it is
// still loading.
func (a *artCache) color(url string, px int) string {
	if url == "" {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.colors[thumbAt(url, px)]
}

func (a *artCache) get(url string, px int) *ui.Bitmap {
	if url == "" {
		return nil
	}
	url = thumbAt(url, px)
	a.mu.Lock()
	if b, ok := a.bitmaps[url]; ok {
		a.mu.Unlock()
		return b
	}
	if a.pending[url] {
		a.mu.Unlock()
		return nil
	}
	a.pending[url] = true
	a.mu.Unlock()

	go a.load(url)
	return nil
}

func (a *artCache) load(url string) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err == nil {
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	}
	var data []byte
	if err == nil {
		var resp *http.Response
		resp, err = a.client.Do(req)
		if err == nil {
			data, err = io.ReadAll(io.LimitReader(resp.Body, 12<<20))
			resp.Body.Close()
		}
	}

	var bmp *ui.Bitmap
	accent := ""
	if err == nil {
		bmp, err = ui.DecodeBitmap(data)
		if err == nil {
			accent = dominantColor(data)
		}
	}

	a.post(func() {
		a.mu.Lock()
		delete(a.pending, url)
		if err == nil && bmp != nil {
			if len(a.bitmaps) > 200 {
				a.bitmaps = make(map[string]*ui.Bitmap)
				a.colors = make(map[string]string)
			}
			a.bitmaps[url] = bmp
			if accent != "" {
				a.colors[url] = accent
			}
		}
		a.mu.Unlock()
	})
}
