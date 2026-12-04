package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
