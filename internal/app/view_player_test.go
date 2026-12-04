package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/player"
)

// The cover's panel buttons switch the right-hand panel, and the shownotes
// stay reachable there rather than under the cover.
func TestPlayerPanelSwitchesToShownotes(t *testing.T) {
	s := testState()
	ep := api.Episode{EID: "e1", Title: "测试单集", Duration: 600}
	ep.Podcast.Title = "测试播客"
	ep.Shownotes = []byte(`"<p>节目介绍正文</p>"`)
	_ = s.player.Load(player.Item{EID: "e1", Title: ep.Title, Podcast: ep.Podcast.Title, Duration: 600}, 0)
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.playerExpanded = true
	s.currentEp = ep
	s.transcript = []api.TranscriptLine{{Start: 0, Text: "第一句"}, {Start: 30, Text: "第二句"}}
	s.transcriptKind = "时间轴"
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		s.Root(c)
	}, 1200, 760)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	if err := tt.Click("简介"); err != nil {
		t.Fatalf("click shownotes tab: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if got := s.PlayerTab(); got != 2 {
		t.Fatalf("panel tab = %d, want 2", got)
	}
	if !tt.HasText("节目介绍正文") {
		t.Fatalf("shownotes not shown: %v", tt.Texts())
	}

	// The collapse button now sits with the other controls; the drag strip
	// must not swallow its click.
	closeInfo, ok := tt.AccessByRole(ui.RoleButton, "收起")
	if !ok {
		t.Fatalf("missing collapse button: %v", tt.AccessAll())
	}
	tt.ClickAt(closeInfo.Bounds.X+closeInfo.Bounds.W/2, closeInfo.Bounds.Y+closeInfo.Bounds.H/2)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if s.PlayerExpanded() {
		t.Fatal("collapse button did not close the player")
	}
}

// The rate popup is narrow and offers exactly the requested ladder.
func TestPlayerSpeedPopup(t *testing.T) {
	s := testState()
	ep := api.Episode{EID: "e1", Title: "测试单集", Duration: 600}
	_ = s.player.Load(player.Item{EID: "e1", Title: ep.Title, Duration: 600}, 0)
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.currentEp = ep
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		s.Root(c)
	}, 1200, 760)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "倍速")
	if !ok {
		t.Fatalf("missing speed button: %v", tt.AccessAll())
	}
	tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	for _, want := range []string{"0.5x", "0.75x", "1.25x", "3.0x"} {
		if !tt.HasText(want) {
			t.Fatalf("speed menu misses %q: %v", want, tt.Texts())
		}
	}
	if tt.HasText("0.8x") {
		t.Fatal("old speed ladder still present")
	}
	if err := tt.Click("1.25x"); err != nil {
		t.Fatalf("choose speed: %v", err)
	}
	tt.Frame()
	if rate := s.player.Rate(); rate != 1.25 {
		t.Fatalf("rate = %v, want 1.25", rate)
	}
}

// The shownotes panel turns chapter timestamps into seek chips, and the top
// bar shows the live audience instead of a "正在播放" caption.
func TestExpandedPlayerShownotesAndLive(t *testing.T) {
	s := testState()
	ep := api.Episode{
		EID: "e1", Title: "厚雪长波", Duration: 600,
		Shownotes: json.RawMessage("<p>本期剧透</p><p>1、00:04 开场</p><p>2、05:30 正题</p>"),
	}
	ep.Podcast.Title = "厚雪长波"
	_ = s.player.Load(player.Item{EID: "e1", Title: ep.Title, Duration: 600}, 0)
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.currentEp = ep
	s.playerExpanded = true
	s.playerTab = 2
	s.liveCount = "12"
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		s.Root(c)
	}, 1200, 800)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	if !tt.HasText("本期剧透") {
		t.Fatalf("shownotes missing: %v", tt.Texts())
	}
	if !tt.HasText("12 人正在听") {
		t.Fatalf("live audience missing: %v", tt.Texts())
	}
	for _, banned := range []string{"正在播放"} {
		if tt.HasText(banned) {
			t.Fatalf("stale caption %q still rendered", banned)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "跳转到 00:04"); !ok {
		t.Fatalf("timestamp chip missing: %v", tt.AccessAll())
	}
	tt.Click("跳转到 00:04")
	tt.Frame()
}

// Hovering the speaker opens the vertical volume rail.
func TestPlayerVolumeHover(t *testing.T) {
	s := testState()
	_ = s.player.Load(player.Item{EID: "e1", Title: "测试单集", Duration: 600}, 0)
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		s.Root(c)
	}, 1200, 760)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "音量")
	if !ok {
		t.Fatalf("missing volume button: %v", tt.AccessAll())
	}
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("80") {
		t.Fatalf("volume flyout did not open: %v", tt.Texts())
	}
}

// The playlist panel must not stay mounted while closed: its leftovers used
// to slide out whenever the player or a page closed.
func TestPlaylistDrawerOnlyExistsWhileOpen(t *testing.T) {
	s := testState()
	_ = s.player.Load(player.Item{EID: "e1", Title: "测试单集", Duration: 600}, 0)
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		s.Root(c)
	}, 1200, 760)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("closed playlist is still mounted as a dialog")
	}

	s.TogglePlaylist()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
		t.Fatalf("open playlist missing: %v", tt.AccessAll())
	}

	// Closing the expanded player must not bring the panel back.
	s.SetPlayerExpanded(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	s.SetPlayerExpanded(false)
	s.ClosePlaylist()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("playlist reappeared after the player closed")
	}
}

// Shownotes without timestamps must never be dressed up as a transcript.
func TestTimelineNeedsRealTimestamps(t *testing.T) {
	if lines := timelineFromShownotes("这是一段没有时间点的节目简介。它只是简介。", 600); len(lines) != 0 {
		t.Fatalf("invented %d timeline lines from plain shownotes", len(lines))
	}
	lines := timelineFromShownotes("00:00 开场\n05:30 正题", 600)
	if len(lines) != 2 {
		t.Fatalf("timeline lines = %d, want 2", len(lines))
	}
}
