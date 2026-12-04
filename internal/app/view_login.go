package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
)

// A short opacity-only cross fade. No scale, slide, colour or focus
// transition, so tab switching stays smooth even while typing.
var loginFade = ui.ElementTransition{
	Duration:     150 * time.Millisecond,
	Ease:         ui.CubicBezier(0.32, 0.72, 0, 1),
	ExitDuration: 90 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.4, 0, 1, 1),
	Enter:        &ui.Motion{Opacity: 0},
	Exit:         &ui.Motion{Opacity: 0},
}

func loginPage(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	// The extra bottom inset lifts the card above the window's midpoint.
	ui.Column(c).Fill().Padding(0, 24, 96, 24).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Column(c).Width(420).Gap(14).Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
				s.appLogo(c, 60)
				display.Text(c, "Timbre", display.TextProps{Strong: true}).FontSize(30)
				label(c, "第三方小宇宙桌面客户端 · 原生 MyGo 版", true)
			})

			ui.Column(c).Width(420).Padding(18).Gap(14).Background(tk.BgContainerSecondary).Radius(14).Children(func() {
				loginTabs(c, s)
				// A fixed-height stage keeps the card from moving when tabs change.
				ui.Box(c).Key(fmt.Sprintf("login-panel-%d", s.LoginTab())).
					Width(384).Height(258).Justify(ui.Center).AlignItems(ui.Center).
					Transition(loginFade).Children(func() {
					if s.LoginTab() == 0 {
						smsForm(c, s)
					} else {
						qrPanel(c, s)
					}
				})
			})

			if msg := s.Message(); msg != "" {
				display.Text(c, msg, display.TextProps{Type: display.TextWarning}).LineHeight(1.5)
			}
			label(c, "登录即表示你已阅读并同意原项目的使用声明", true)
			label(c, "版本 "+bridge.APP_VERSION, true)
		})
	})
}

// loginTabPill is the identity shared by the highlight behind the active tab,
// so switching tabs slides it across instead of blinking.
type loginTabPill struct{}

var loginTabSlide = ui.ElementTransition{
	Duration: 220 * time.Millisecond,
	Ease:     ui.CubicBezier(0.32, 0.72, 0, 1),
	Match:    loginTabPill{},
}

// loginTabs is two centred text buttons with a highlight that glides from one
// to the other.
func loginTabs(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	active := s.LoginTab()
	ui.Row(c).Height(38).Justify(ui.Center).AlignItems(ui.Center).Gap(4).Label("login-tabs").Children(func() {
		for i, title := range []string{"短信登录", "扫码登录"} {
			b := ui.ButtonBase(c).Height(34).PaddingX(18).Radius(8).
				FontSize(13).FontWeight(500).Cursor(ui.CursorPointer)
			if i == active {
				b.TextColor(tk.Text)
			} else {
				b.TextColor(tk.TextSecondary)
			}
			if b.Clicked() {
				s.SetLoginTab(i)
			}
			b.Children(func() {
				if i == active {
					ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).
						Radius(8).Background(tk.FillSecondary).ZIndex(-1).Transition(loginTabSlide)
				}
				ui.Text(c, title).SingleLine()
			})
		}
	})
}

func smsForm(c *ui.Context, s *State) {
	ui.Column(c).Width(348).Gap(10).Children(func() {
		loginInput(c, &s.phone, "手机号", lucide.Smartphone()).Height(40).Label("login-phone")
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			loginInput(c, &s.code, "验证码", lucide.Shield()).Grow(1).Height(40).Label("login-code")
			countdown := s.Countdown()
			text := "获取验证码"
			if countdown > 0 {
				text = fmt.Sprintf("%ds", countdown)
			}
			flatButton(c, text, false, countdown > 0, s.SendCode).Width(104).Height(40)
		})
		flatButton(c, "登录", true, false, s.LoginWithCode).Height(40)
		flatButton(c, "手机号收不到验证码？使用网页版登录", false, false, s.OpenWebLogin).Height(38)
		label(c, "获取验证码会在浏览器打开小宇宙官方人机验证，通过后验证码会发送到手机。", true)
	})
}

// loginInput avoids Lobe's focus-ring transition, which makes typing feel
// laggy in a native window.
func loginInput(c *ui.Context, value *string, placeholder string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).Gap(8).PaddingX(12).AlignItems(ui.Center).
		Radius(tk.BorderRadius).Background(tk.FillQuaternary).Border(1, tk.Border)
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(15).TextColor(tk.TextTertiary)
		}
		ui.TextInputBase(c, value).Grow(1).FocusRing(false).Placeholder(placeholder).
			PlaceholderColor(tk.TextPlaceholder).FontSize(13)
	})
	return row
}

func flatButton(c *ui.Context, title string, primary, disabled bool, onClick func()) ui.Element {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).PaddingX(16).Radius(tk.BorderRadius).
		FontSize(13).FontWeight(500).Shrink(0)
	if primary {
		b.Background(tk.Primary).TextColor(tk.PrimaryForeground)
	} else {
		b.Background(tk.FillSecondary).TextColor(tk.Text)
	}
	if !disabled {
		b.Cursor(ui.CursorPointer)
	}
	if b.Clicked() && !disabled {
		onClick()
	}
	b.Children(func() { ui.Text(c, title).SingleLine() })
	return b
}

func qrPanel(c *ui.Context, s *State) {
	url, status := s.QRCode()
	tk := theme.TokensOf(c)
	ui.Column(c).Width(348).AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
		switch {
		case url != "" && status == "EXPIRED":
			// A stale code must not look scannable.
			ui.Box(c).Size(160, 160).Radius(12).Background(tk.FillQuaternary).Center().Children(func() {
				label(c, "二维码已失效", true)
			})
			label(c, "二维码已失效，请重新获取", true)
			flatButton(c, "重新获取", true, false, s.StartQRLogin).Width(104).Height(36)
		case url != "":
			state := code.QRActive
			hint := "请使用小宇宙 App 扫码"
			switch status {
			case "CREATING":
				state = code.QRLoading
				hint = "正在生成二维码…"
			case "SCANNED":
				hint = "已扫描，请在手机上确认"
			case "USED":
				hint = "登录成功，正在进入…"
			}
			code.QRCode(c, url, code.QRCodeProps{Size: 160, Status: state})
			label(c, hint, true)
		case status == "CREATING":
			ui.Box(c).Size(160, 160).Radius(12).Background(tk.FillQuaternary)
			label(c, "正在生成二维码…", true)
		default:
			// Never draw a placeholder QR: a failed request must not look like
			// a usable code.
			ui.Box(c).Size(160, 160).Radius(12).Background(tk.FillQuaternary).Center().Children(func() {
				label(c, "二维码获取失败", true)
			})
			flatButton(c, "重试", false, false, s.StartQRLogin).Width(90).Height(36)
		}
		flatButton(c, "改用网页版登录", false, false, s.OpenWebLogin).Height(34)
	})
}

// webLoginOverlay shows the official account site inside the window. The
// session it creates is read back from the web view's cookies, so the app
// receives the same account, subscriptions and history as the web client.
func webLoginOverlay(c *ui.Context, s *State) {
	if !s.IsWebLoginOpen() {
		return
	}
	tk := theme.TokensOf(c)
	ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(200).
		Background(tk.BgLayout).Children(func() {
		ui.Row(c).Height(48).Shrink(0).Padding(0, 12, 0, 76).Gap(8).AlignItems(ui.Center).
			Background(tk.BgContainerSecondary).Border(0, tk.Border).Children(func() {
			display.Text(c, "小宇宙网页版登录", display.TextProps{Strong: true}).FontSize(14)
			label(c, "登录成功后会自动返回 Timbre", true)
			if s.WebLoginStuck() {
				display.Text(c, "页面没有加载出来，请点击刷新重试", display.TextProps{Type: display.TextWarning}).FontSize(12)
			}
			ui.Box(c).Grow(1)
			flatButton(c, "刷新", false, false, s.ReloadWebLogin).Width(56).Height(30)
			flatButton(c, "关闭", false, false, s.CloseWebLogin).Width(72).Height(30)
		})
		if view := s.WebLoginView(); view != nil {
			ui.WebView(c, view).Grow(1).Basis(0).MinHeight(0)
		} else {
			ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
				display.Text(c, "正在加载小宇宙登录页…", display.TextProps{}).FontSize(14)
				label(c, "首次加载可能需要几秒", true)
			})
		}
	})
}

func (s *State) appLogo(c *ui.Context, size float32) bool {
	tk := theme.TokensOf(c)
	mark := ui.Box(c).Size(size, size).Radius(size / 4).Background(tk.Primary).Center()
	mark.Children(func() {
		ui.Text(c, "T").FontSize(size * 0.55).TextColor(tk.PrimaryForeground).Bold()
	})
	return false
}
