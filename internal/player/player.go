// Package player implements the native audio playback of Timbre. It keeps
// the original web player's behaviour: streaming sources, seeking, volume,
// speed, a playlist and automatic next-episode playback, but decodes and
// plays everything in pure Go through MyGo's audio package.
package player

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
)

type Item struct {
	URL       string
	EID       string
	PID       string
	Title     string
	Cover     string
	Podcast   string
	Duration  float64
	IsTrial   bool
}

// httpSeeker streams an HTTP resource while satisfying io.ReadSeeker, so
// MyGo's decoder can seek without downloading the whole episode first.
type httpSeeker struct {
	mu      sync.Mutex
	client  *http.Client
	url     string
	body    io.ReadCloser
	pos     int64
	length  int64
	headers http.Header
}

func newHTTPSeeker(url string) *httpSeeker {
	return &httpSeeker{client: &http.Client{Timeout: 0}, url: url, length: -1}
}

func (s *httpSeeker) open(at int64) error {
	if s.body != nil {
		_ = s.body.Close()
		s.body = nil
	}
	req, err := http.NewRequest(http.MethodGet, s.url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "timbre/0.9.3")
	if at > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", at))
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return fmt.Errorf("音频请求失败: HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusPartialContent {
		if cl := resp.ContentLength; cl > 0 {
			s.length = at + cl
		}
	} else if cl := resp.ContentLength; cl > 0 {
		s.length = cl
	}
	s.headers = resp.Header
	s.body = resp.Body
	s.pos = at
	return nil
}

func (s *httpSeeker) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.body == nil {
		if err := s.open(s.pos); err != nil {
			return 0, err
		}
	}
	n, err := s.body.Read(p)
	s.pos += int64(n)
	if err == io.EOF {
		_ = s.body.Close()
		s.body = nil
	}
	return n, err
}

func (s *httpSeeker) Seek(offset int64, whence int) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	base := int64(0)
	switch whence {
	case io.SeekCurrent:
		base = s.pos
	case io.SeekEnd:
		base = s.length
	case io.SeekStart:
	default:
		return 0, errors.New("invalid whence")
	}
	next := base + offset
	if next < 0 {
		next = 0
	}
	if next == s.pos && s.body != nil {
		return next, nil
	}
	if err := s.open(next); err != nil {
		return 0, err
	}
	return next, nil
}

func (s *httpSeeker) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.body != nil {
		err := s.body.Close()
		s.body = nil
		return err
	}
	return nil
}

// Player owns the single native audio engine and the playlist.
type Player struct {
	mu       sync.Mutex
	engine   *audio.Player
	seeker   *httpSeeker
	current  Item
	queue    []Item
	volume   float64
	rate     float64
	playing  bool
	loading  bool
	err      string
	OnChange func()
	OnEnded  func(Item)
}

func New() *Player {
	p := &Player{volume: 0.8, rate: 1}
	go func() {
		tick := time.NewTicker(500 * time.Millisecond)
		defer tick.Stop()
		for range tick.C {
			p.mu.Lock()
			engine, changed := p.engine, false
			if engine != nil && p.playing && engine.Playing() {
				changed = true
			}
			p.mu.Unlock()
			if changed {
				p.notify()
			}
		}
	}()
	return p
}

func (p *Player) notify() {
	if p.OnChange != nil {
		p.OnChange()
	}
}

// Load opens a new stream and leaves it paused, like the web player's load().
func (p *Player) Load(item Item, startAt float64) error {
	p.mu.Lock()
	if p.engine != nil {
		p.engine.Close()
		p.engine = nil
	}
	if p.seeker != nil {
		_ = p.seeker.Close()
	}
	p.current = item
	p.loading = true
	p.err = ""
	p.playing = false
	p.mu.Unlock()
	p.notify()

	seeker := newHTTPSeeker(item.URL)
	engine, err := audio.OpenStream(seeker)
	if err != nil {
		p.mu.Lock()
		p.seeker = seeker
		p.loading = false
		p.err = err.Error()
		p.mu.Unlock()
		p.notify()
		return err
	}

	p.mu.Lock()
	p.seeker = seeker
	p.engine = engine
	p.loading = false
	p.engine.SetVolume(p.volume).SetSpeed(p.rate).SetPreservesPitch(true)
	if startAt > 0 && startAt < p.DurationLocked() {
		p.engine.Seek(time.Duration(startAt * float64(time.Second)))
	}
	engine.OnEnd(func() {
		p.mu.Lock()
		p.playing = false
		p.mu.Unlock()
		if p.OnEnded != nil {
			p.OnEnded(p.Current())
		}
		p.PlayNext()
	})
	p.mu.Unlock()
	p.notify()
	return nil
}

func (p *Player) DurationLocked() float64 {
	if p.engine == nil {
		return 0
	}
	return p.engine.Duration().Seconds()
}

func (p *Player) Play() {
	p.mu.Lock()
	if p.engine == nil {
		p.mu.Unlock()
		return
	}
	p.engine.Play()
	p.playing = true
	p.mu.Unlock()
	p.notify()
}

func (p *Player) Pause() {
	p.mu.Lock()
	if p.engine != nil {
		p.engine.Pause()
	}
	p.playing = false
	p.mu.Unlock()
	p.notify()
}

func (p *Player) Toggle() {
	if p.IsPlaying() {
		p.Pause()
	} else {
		p.Play()
	}
}

func (p *Player) Stop() {
	p.mu.Lock()
	if p.engine != nil {
		p.engine.Stop()
	}
	p.playing = false
	p.mu.Unlock()
	p.notify()
}

func (p *Player) Seek(seconds float64) {
	p.mu.Lock()
	if p.engine != nil {
		p.engine.Seek(time.Duration(seconds * float64(time.Second)))
	}
	p.mu.Unlock()
	p.notify()
}

func (p *Player) Skip(delta float64) {
	p.Seek(p.Position() + delta)
}

func (p *Player) SetVolume(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	p.mu.Lock()
	p.volume = v
	if p.engine != nil {
		p.engine.SetVolume(v)
	}
	p.mu.Unlock()
	p.notify()
}

func (p *Player) SetRate(rate float64) {
	p.mu.Lock()
	p.rate = rate
	if p.engine != nil {
		p.engine.SetSpeed(rate)
	}
	p.mu.Unlock()
	p.notify()
}

func (p *Player) Position() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.engine == nil {
		return 0
	}
	return p.engine.Position().Seconds()
}

func (p *Player) Duration() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.DurationLocked()
}

func (p *Player) Volume() float64 { p.mu.Lock(); defer p.mu.Unlock(); return p.volume }
func (p *Player) Rate() float64   { p.mu.Lock(); defer p.mu.Unlock(); return p.rate }
func (p *Player) IsPlaying() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.playing }
func (p *Player) IsLoading() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.loading }
func (p *Player) Err() string     { p.mu.Lock(); defer p.mu.Unlock(); return p.err }

func (p *Player) Current() Item {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current
}

func (p *Player) HasCurrent() bool { return p.Current().EID != "" }

func (p *Player) AddToPlaylist(items ...Item) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	added := 0
	for _, item := range items {
		found := false
		for _, old := range p.queue {
			if old.EID == item.EID {
				found = true
				break
			}
		}
		if !found {
			p.queue = append(p.queue, item)
			added++
		}
	}
	return added
}

func (p *Player) Queue() []Item {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Item(nil), p.queue...)
}

func (p *Player) RemoveFromPlaylist(eid string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, item := range p.queue {
		if item.EID == eid {
			p.queue = append(p.queue[:i], p.queue[i+1:]...)
			break
		}
	}
}

func (p *Player) ClearPlaylist() {
	p.mu.Lock()
	p.queue = nil
	p.mu.Unlock()
	p.notify()
}

func (p *Player) PlayNext() {
	p.mu.Lock()
	var next Item
	found := false
	for i, item := range p.queue {
		if item.EID == p.current.EID {
			if i+1 < len(p.queue) {
				next = p.queue[i+1]
				found = true
			}
			break
		}
	}
	if !found && len(p.queue) > 0 && p.current.EID == "" {
		next = p.queue[0]
		found = true
	}
	p.mu.Unlock()
	if found {
		go func() {
			if err := p.Load(next, 0); err == nil {
				p.Play()
			}
		}()
	}
}

// ContentLength exposes Content-Type/Length of the current stream for debug.
func (p *Player) ContentType() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.seeker == nil {
		return ""
	}
	return strconv.Quote(p.seeker.headers.Get("Content-Type"))
}
