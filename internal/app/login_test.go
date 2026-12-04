package app

import (
	"testing"
	"time"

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
	if tt.HasText("区号") {
		t.Error("area code field should not be shown")
	}
	if _, ok := tt.Access("login-phone"); !ok {
		t.Error("phone field is missing")
	}
	if _, ok := tt.Access("login-code"); !ok {
		t.Error("code field is missing")
	}
}

func TestLoginTabsFadeWithoutMovingCard(t *testing.T) {
	s := testState()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()
	before, ok := tt.Access("login-tabs")
	if !ok {
		t.Fatal("no tab switcher")
	}

	s.mu.Lock()
	s.loginTab = 1
	s.qrURL = "https://example.com/login"
	s.qrStatus = "WAITING"
	s.mu.Unlock()
	tt.Frame()
	after, ok := tt.Access("login-tabs")
	if !ok {
		t.Fatal("tab switcher vanished")
	}
	if before.Bounds.X != after.Bounds.X || before.Bounds.Y != after.Bounds.Y ||
		before.Bounds.W != after.Bounds.W || before.Bounds.H != after.Bounds.H {
		t.Fatalf("tab switcher moved: %+v -> %+v", before.Bounds, after.Bounds)
	}
	if !tt.FramePending() {
		t.Fatal("tab switching has no fade transition")
	}
	for i := 0; tt.FramePending() && i < 60; i++ {
		tt.Advance(10 * time.Millisecond)
	}
}

func TestQRFailureDoesNotDrawPlaceholderCode(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loginTab, s.qrURL, s.qrStatus = 1, "", "FAILED"
	s.mu.Unlock()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()
	if !tt.HasText("二维码获取失败") {
		t.Fatalf("failure state missing: %v", tt.Texts())
	}
	if tt.HasText("请使用小宇宙 App 扫码") {
		t.Fatal("failed QR request still renders a usable-code hint")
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

func TestQRScannedAndConfirmedHints(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loginTab, s.qrURL, s.qrStatus = 1, "https://example.com/login", "SCANNED"
	s.mu.Unlock()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()
	if !tt.HasText("已扫描，请在手机上确认") {
		t.Fatalf("scanned hint missing: %v", tt.Texts())
	}

	s.mu.Lock()
	s.qrStatus = "USED"
	s.mu.Unlock()
	tt.Frame()
	if !tt.HasText("登录成功，正在进入…") {
		t.Fatalf("confirmed hint missing: %v", tt.Texts())
	}
}

func TestQRExpiredOffersRetry(t *testing.T) {
	s := testState()
	s.mu.Lock()
	s.loginTab, s.qrURL, s.qrStatus = 1, "https://example.com/login", "EXPIRED"
	s.mu.Unlock()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		loginPage(c, s)
	}, 1000, 700)
	tt.Frame()
	if !tt.HasText("二维码已失效，请重新获取") {
		t.Fatalf("expired hint missing: %v", tt.Texts())
	}
	if !tt.HasText("重新获取") {
		t.Fatalf("retry button missing: %v", tt.Texts())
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
