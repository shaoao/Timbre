package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The original client puts the four sections in the top bar; the old sidebar
// is gone and status messages no longer live in the title bar.
func TestRootTopNavigation(t *testing.T) {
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

	for _, want := range []string{"首页", "订阅", "收藏", "设置"} {
		if !tt.HasText(want) {
			t.Fatalf("top navigation missing %q: %v", want, tt.Texts())
		}
	}
	if tt.HasText("不该出现在左上角的提示") {
		t.Fatal("title bar still renders status messages")
	}
	if tt.HasText("发现播客") || tt.HasText("Timbre") {
		t.Fatal("old sidebar is still rendered")
	}
}
