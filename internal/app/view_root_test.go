package app

import (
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
