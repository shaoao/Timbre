package app

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/shaoao/timbre/internal/api"
)

// accentInvalidate asks the render loop to repaint once a cover has been
// sampled. The window repaints only on demand, so without it the tint would
// arrive after the player had already been drawn with its fallback.
var accentInvalidate = func() {}

type accentEntry struct {
	color ui.Color
	valid bool
}

var (
	accentMu      sync.Mutex
	accentCache   = map[string]accentEntry{}
	accentLoading = map[string]bool{}
	accentHTTP    = &http.Client{Timeout: 6 * time.Second}
)

// coverAccent returns a tasteful accent colour taken from the cover: the most
// saturated family of colours, lifted into the range a Xiaoyuzhou player uses.
// The fallback shows until the image has been sampled in the background.
func coverAccent(url string, fallback ui.Color) ui.Color {
	if url == "" {
		return fallback
	}
	accentMu.Lock()
	entry, ok := accentCache[url]
	loading := accentLoading[url]
	if !ok && !loading {
		accentLoading[url] = true
		go sampleCover(url)
	}
	accentMu.Unlock()
	if ok && entry.valid {
		return entry.color
	}
	return fallback
}

func sampleCover(url string) {
	color, ok := fetchCoverAccent(url)
	accentMu.Lock()
	accentCache[url] = accentEntry{color: color, valid: ok}
	delete(accentLoading, url)
	accentMu.Unlock()
	if ok {
		accentInvalidate()
	}
}

func fetchCoverAccent(url string) (ui.Color, bool) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return ui.Color{}, false
	}
	req.Header.Set("User-Agent", userAgentHeader)
	resp, err := accentHTTP.Do(req)
	if err != nil {
		return ui.Color{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ui.Color{}, false
	}
	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return ui.Color{}, false
	}
	return dominantAccent(img)
}

const userAgentHeader = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"

// dominantAccent buckets the cover's colourful pixels by hue and returns an
// averaged colour from the strongest bucket, nudged into a pleasing range.
func dominantAccent(img image.Image) (ui.Color, bool) {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return ui.Color{}, false
	}
	step := max(1, min(b.Dx(), b.Dy())/48)
	var (
		weights [12]float64
		sums    [12][3]float64
	)
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x4000 {
				continue
			}
			r, g, bl := float64(r16>>8)/255, float64(g16>>8)/255, float64(b16>>8)/255
			h, s, v := rgbToHSV(r, g, bl)
			if v < 0.12 || v > 0.96 || s < 0.16 {
				continue
			}
			// Mid-bright, saturated colours say the most about a cover.
			weight := s * s * (1 - abs(v-0.55))
			idx := int(h/30) % 12
			weights[idx] += weight
			sums[idx][0] += r * weight
			sums[idx][1] += g * weight
			sums[idx][2] += bl * weight
		}
	}
	best := -1
	for i, w := range weights {
		if w <= 0 {
			continue
		}
		if best < 0 || w > weights[best] {
			best = i
		}
	}
	if best < 0 || weights[best] <= 0 {
		return ui.Color{}, false
	}
	r := sums[best][0] / weights[best]
	g := sums[best][1] / weights[best]
	bl := sums[best][2] / weights[best]
	h, s, v := rgbToHSV(r, g, bl)
	// Keep the hue, but land every cover in a fresh, lively band: Xiaoyuzhou's
	// palette is bright rather than muddy, so the accent never reads as black.
	if s < 0.48 {
		s = 0.48
	}
	if s > 0.82 {
		s = 0.82
	}
	if v < 0.54 {
		v = 0.54
	}
	if v > 0.82 {
		v = 0.82
	}
	r, g, bl = hsvToRGB(h, s, v)
	return ui.RGB(byte(r*255), byte(g*255), byte(bl*255)), true
}

func rgbToHSV(r, g, b float64) (h, s, v float64) {
	maxc := max(r, max(g, b))
	minc := min(r, min(g, b))
	v = maxc
	d := maxc - minc
	if maxc <= 0 || d == 0 {
		return 0, 0, v
	}
	s = d / maxc
	switch maxc {
	case r:
		h = (g - b) / d
		if h < 0 {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, v
}

func hsvToRGB(h, s, v float64) (r, g, b float64) {
	if s <= 0 {
		return v, v, v
	}
	h = mod(h, 360)
	c := v * s
	x := c * (1 - abs(mod(h/60, 2)-1))
	m := v - c
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func mod(a, b float64) float64 {
	for a >= b {
		a -= b
	}
	return a
}

// episodeAccent resolves the accent for an episode: its cover when sampled,
// otherwise the podcast's own colour or Xiaoyuzhou yellow.
func episodeAccent(ep api.Episode, fallback ui.Color) ui.Color {
	url := ""
	if ep.Image.PicURL != "" {
		url = ep.Image.PicURL
	} else if ep.Podcast.Image.PicURL != "" {
		url = ep.Podcast.Image.PicURL
	}
	return coverAccent(url, podcastTint(ep, fallback))
}
