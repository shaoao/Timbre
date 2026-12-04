package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/shaoao/timbre/internal/api"
)

// The gear in the title bar is the only way into settings now.
func TestGearOpensSettings(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loggedIn = true
	s.route = RouteHome
	s.user = api.User{UID: "me", Nickname: "我自己"}
	s.mu.Unlock()

	tt := ui.NewTester(func(c *ui.Context) { s.Root(c) }, 1200, 760)
	tt.Frame()
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("settings gear is not clickable: %v", err)
	}
	tt.Frame()
	if got := s.Route(); got != RouteSetting {
		t.Fatalf("route = %q, want setting", got)
	}
}

// Opening someone else's profile must not replace the signed-in account.
func TestViewedProfileIsSeparateFromSignedInUser(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loggedIn = true
	s.user = api.User{UID: "me", Nickname: "我自己"}
	s.viewedUser = api.User{UID: "other", Nickname: "别人"}
	s.route = RouteProfile
	s.mu.Unlock()

	if got := s.CurrentUser().UID; got != "me" {
		t.Fatalf("signed-in user changed to %q", got)
	}
	viewed, _, _, _, _, _ := s.ProfileView()
	if viewed.UID != "other" {
		t.Fatalf("viewed profile = %q", viewed.UID)
	}
}
