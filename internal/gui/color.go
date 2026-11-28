package gui

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
	"math"
)

// dominantColor samples artwork and returns a vivid, mid-lightness accent
// colour as "#rrggbb", or "" when the image cannot be decoded. Flat averaging
// looks muddy, so buckets compete on vividness as well as area.
func dominantColor(data []byte) string {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	b := img.Bounds()
	step := max(1, max(b.Dx(), b.Dy())/48)

	type sum struct{ r, g, b, n int }
	buckets := make(map[int]*sum, 64)
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
			key := r>>4<<8 | g>>4<<4 | bl>>4
			s := buckets[key]
			if s == nil {
				s = &sum{}
				buckets[key] = s
			}
			s.r, s.g, s.b, s.n = s.r+r, s.g+g, s.b+bl, s.n+1
		}
	}

	bestScore := 0.0
	var br, bg, bb int
	for _, s := range buckets {
		r, g, bl := s.r/s.n, s.g/s.n, s.b/s.n
		_, sat, light := rgbToHSL(r, g, bl)
		// Skip near-grey pixels: their hue is noise once boosted.
		if sat < 0.12 || light < 0.12 || light > 0.82 {
			continue
		}
		// Area matters, but a flat grey wall must lose to a small logo.
		score := float64(s.n) * (0.05 + sat)
		if score > bestScore {
			bestScore = score
			br, bg, bb = r, g, bl
		}
	}
	if bestScore == 0 {
		return ""
	}

	h, sat, light := rgbToHSL(br, bg, bb)
	sat = max(sat, 0.45)
	light = min(max(light, 0.48), 0.66)
	r, g, bl := hslToRGB(h, sat, light)
	return fmt.Sprintf("#%02x%02x%02x", r, g, bl)
}

func rgbToHSL(r, g, b int) (h, s, l float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	hi, lo := max(rf, gf, bf), min(rf, gf, bf)
	l = (hi + lo) / 2
	if hi == lo {
		return 0, 0, l
	}
	d := hi - lo
	if l > 0.5 {
		s = d / (2 - hi - lo)
	} else {
		s = d / (hi + lo)
	}
	switch hi {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	return h * 60, s, l
}

func hslToRGB(h, s, l float64) (r, g, b int) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var rf, gf, bf float64
	switch {
	case h < 60:
		rf, gf, bf = c, x, 0
	case h < 120:
		rf, gf, bf = x, c, 0
	case h < 180:
		rf, gf, bf = 0, c, x
	case h < 240:
		rf, gf, bf = 0, x, c
	case h < 300:
		rf, gf, bf = x, 0, c
	default:
		rf, gf, bf = c, 0, x
	}
	return int(math.Round((rf + m) * 255)), int(math.Round((gf + m) * 255)), int(math.Round((bf + m) * 255))
}
