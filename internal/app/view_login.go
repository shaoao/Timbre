package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
)

// loginPage is deliberately animation-free: the login window redraws on every
// keystroke, so transitions on the tab indicator and buttons make it feel slow.
func loginPage(c *ui.Context, s *State) {
	ui.Column(c).Fill().Padding(24).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Column(c).Width(420).MaxWidth(420).Gap(16).Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
				s.appLogo(c, 68)
				display.Text(c, "Timbre", display.TextProps{Strong: true}).FontSize(32)
				label(c, "第三方小宇宙桌面客户端 · 原生 MyGo 版", true)
			})

			layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).Padding(22).Gap(16).Children(func() {
				loginTabs(c, s)
				if s.LoginTab() == 0 {
					smsForm(c, s)
				} else {
					qrPanel(c, s)
				}
			})

			if msg := s.Message(); msg != "" {
				display.Text(c, msg, display.TextProps{Type: display.TextWarning}).LineHeight(1.5)
			}
			label(c, "登录即表示你已阅读并同意原项目的使用声明", true)
			label(c, "版本 "+bridge.APP_VERSION, true)
		})
	})
}

// loginTabs draws a plain, centered segmented control without Lobe's 240ms
// slide transition.
func loginTabs(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Gap(4).Padding(3).
		Radius(10).Background(tk.BgLayout).Border(1, tk.FillQuaternary).Label("login-tabs").Children(func() {
		for i, title := range []string{"短信登录", "扫码登录"} {
			active := s.LoginTab() == i
			b := ui.ButtonBase(c).Height(32).PaddingX(18).Radius(7).
				FontSize(13).FontWeight(500).Cursor(ui.CursorPointer)
			if active {
				b.Background(tk.BgElevated).TextColor(tk.Text)
			} else {
				b.TextColor(tk.TextSecondary)
			}
			if b.Clicked() {
				s.SetLoginTab(i)
			}
			b.Children(func() { ui.Text(c, title).SingleLine() })
		}
	})
}

func smsForm(c *ui.Context, s *State) {
	loginInput(c, &s.phone, "手机号", lucide.Smartphone())
	loginInput(c, &s.areaCode, "区号（可选，默认 +86）", lucide.Globe())
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		loginInput(c, &s.code, "验证码", lucide.Shield()).Grow(1)
		countdown := s.Countdown()
		text := "获取验证码"
		if countdown > 0 {
			text = fmt.Sprintf("%ds", countdown)
		}
		flatButton(c, text, false, countdown > 0, s.SendCode).Width(92)
	})
	flatButton(c, "登录", true, false, s.LoginWithCode)
}

// loginInput is a static field: Lobe's Input animates its focus ring and fill
// for 150ms, which is noticeable on every keystroke in a native window.
func loginInput(c *ui.Context, value *string, placeholder string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).Height(40).Gap(8).PaddingX(12).AlignItems(ui.Center).
		Radius(tk.BorderRadius).Background(tk.FillQuaternary).Border(1, tk.Border)
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(15).TextColor(tk.TextTertiary)
		}
		ui.TextInputBase(c, value).Grow(1).Placeholder(placeholder).
			PlaceholderColor(tk.TextPlaceholder).FontSize(13)
	})
	return row
}

// flatButton is a static button: no hover/press color transition, no pose
// animation, so typing and switching tabs keep the frame budget free.
func flatButton(c *ui.Context, title string, primary, disabled bool, onClick func()) ui.Element {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).Height(36).PaddingX(16).Radius(tk.BorderRadius).
		FontSize(13).FontWeight(500).Shrink(0)
	if primary {
		b.Background(tk.Primary).TextColor(tk.PrimaryForeground)
	} else {
		b.Background(tk.FillSecondary).TextColor(tk.Text).Border(1, tk.FillQuaternary)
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
	value := url
	if value == "" {
		// Placeholder keeps the card stable while the code is being created.
		value = "https://timbre.app/qrcode"
	}
	state := code.QRActive
	if url == "" || status == "CREATING" {
		state = code.QRLoading
	}
	if status == "EXPIRED" {
		state = code.QRExpired
	}
	if status == "FAILED" {
		state = code.QRActive
	}
	ui.Row(c).Justify(ui.Center).Children(func() {
		code.QRCode(c, value, code.QRCodeProps{Size: 190, Status: state})
	})
	switch status {
	case "CREATING":
		label(c, "正在生成二维码…", true)
	case "SCANNED":
		label(c, "已扫描，请在手机上确认", true)
	case "EXPIRED":
		label(c, "二维码已过期，正在自动刷新…", true)
	case "FAILED":
		label(c, "二维码生成失败，请检查网络后重新切换登录方式", true)
	default:
		label(c, "请使用小宇宙 App 扫码", true)
	}
}

func (s *State) appLogo(c *ui.Context, size float32) bool {
	// A simple letter mark keeps the login screen lightweight and theme aware.
	tk := theme.TokensOf(c)
	mark := ui.Box(c).Size(size, size).Radius(size / 4).Background(tk.Primary).Center()
	mark.Children(func() {
		ui.Text(c, "T").FontSize(size * 0.55).TextColor(tk.PrimaryForeground).Bold()
	})
	return false
}
