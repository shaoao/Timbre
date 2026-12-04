package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/player"
)

func testState() *State {
	return NewState(api.NewClient(), nil, player.New())
}

// The login card and its tab switcher must be centered in the window.
func TestLoginPageCentered(t *testing.T) {
	s := testState()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()

	info, ok := tt.Access("login-tabs")
	if !ok {
		t.Fatal("no centered tab switcher")
	}
	b := info.Bounds
	center := b.X + b.W/2
	if center < 486 || center > 514 {
		t.Fatalf("tab switcher center = %.1f, want 500", center)
	}
	for _, want := range []string{"Timbre", "短信登录", "扫码登录", "登录"} {
		if !tt.HasText(want) {
			t.Errorf("login page misses %q", want)
		}
	}
}

func TestPhoneValidation(t *testing.T) {
	for _, v := range []string{"13800138000", "+8613800138000", "86-138 0013 8000"} {
		if !validPhone(v) {
			t.Errorf("validPhone(%q) = false", v)
		}
	}
	for _, v := range []string{"", "123", "abc", "138001380001111111111"} {
		if validPhone(v) {
			t.Errorf("validPhone(%q) = true", v)
		}
	}
}

func TestQRTabRendersCodeImmediately(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loginTab = 1
	s.qrURL = "https://example.com/login"
	s.qrStatus = "WAITING"
	s.mu.Unlock()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()
	if !tt.HasText("请使用小宇宙 App 扫码") {
		t.Fatalf("QR page misses scan hint: %v", tt.Texts())
	}
}
