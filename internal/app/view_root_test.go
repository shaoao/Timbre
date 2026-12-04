package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/shaoao/timbre/internal/api"
)

// The shell now keeps navigation in the floating icon rail and search in the
// middle of the title bar. Status messages must not leak into the title bar.
func TestRootShell(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.message = "不该出现在左上角的提示"
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		s.Root(c)
	}, 1200, 760)
	tt.Frame()

	if !tt.HasText("设置") {
		t.Fatalf("title bar missing settings: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, ""); !ok {
		t.Fatalf("title bar missing centered search: %v", tt.Texts())
	}
	if tt.HasText("不该出现在左上角的提示") {
		t.Fatal("title bar still renders status messages")
	}
	if tt.HasText("发现播客") || tt.HasText("Timbre") {
		t.Fatal("old sidebar is still rendered")
	}
}

// 精选节目 fills its row: six covers share the width instead of leaving an
// empty strip on the right.
func TestFeaturedPodcastsFillTheRow(t *testing.T) {
	s := testState()
	var pods []api.Podcast
	for i := 0; i < 8; i++ {
		pod := api.Podcast{PID: fmt.Sprintf("p%d", i), Title: fmt.Sprintf("节目 %d", i), SubscriptionCount: 1000}
		pods = append(pods, pod)
	}
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.home = homeData{Recommended: pods}
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) { s.Root(c) }, 1280, 800)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	var firstRow int
	var right float32
	for i := 0; i < 8; i++ {
		el, ok := tt.Access(fmt.Sprintf("打开节目 节目 %d", i))
		if !ok {
			continue
		}
		if firstRow == 0 {
			firstRow = int(el.Bounds.Y)
		}
		if int(el.Bounds.Y) != firstRow {
			continue
		}
		if r := el.Bounds.X + el.Bounds.W; r > right {
			right = r
		}
	}
	if right < 1180 {
		t.Fatalf("featured grid stops at %.0f, leaving the right side empty", right)
	}
}

// The wheel must move the home shelf: the scroll area used to grow with its
// content, leaving nothing to scroll.
func TestHomeScrollsWithWheel(t *testing.T) {
	s := testState()
	eps := []api.Episode{
		{EID: "e1", Title: "第一期", Duration: 1200},
		{EID: "e2", Title: "第二期", Duration: 1200},
	}
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.home = homeData{Popular: eps, EditorPicks: eps, NewPodcasts: eps}
	s.played = eps
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) {
		s.Root(c)
	}, 1200, 760)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	before, ok := tt.Access("大家都在听")
	if !ok {
		t.Fatalf("missing home section: %v", tt.Texts())
	}
	tt.Move(600, 420)
	tt.Frame()
	tt.Wheel(600, 420, 0, 120)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	after, ok := tt.Access("大家都在听")
	if !ok {
		t.Fatal("section disappeared after scrolling")
	}
	if after.Bounds.Y >= before.Bounds.Y {
		t.Fatalf("wheel did not scroll: before %.1f, after %.1f", before.Bounds.Y, after.Bounds.Y)
	}
}
