package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/code"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
)

func loginPage(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	page := ui.Column(c).Fill().Padding(32).Background(tk.BgLayout).Children(func() {
		ui.Column(c).MaxWidth(420).AlignSelf(ui.Center).Gap(18).Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
				if s.appLogo(c, 72) {
					// The embedded logo is drawn as a rounded image by the app root.
				}
				display.Text(c, "Timbre", display.TextProps{Strong: true}).FontSize(34)
				label(c, "第三方小宇宙桌面客户端 · 原生 MyGo 版", true)
			})
			card := layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).Padding(20).Gap(16)
			card.Children(func() {
				action.Segmented(c, &s.loginTab, []string{"短信登录", "扫码登录"}, action.SegmentedProps{})
				if s.LoginTab() == 0 {
					field.Input(c, &s.phone, field.InputProps{Placeholder: "手机号", Prefix: lucide.Smartphone()})
					field.Input(c, &s.areaCode, field.InputProps{Placeholder: "区号（可选，默认 +86）", Prefix: lucide.Globe()})
					ui.Row(c).Gap(8).Children(func() {
						field.Input(c, &s.code, field.InputProps{Placeholder: "验证码", Prefix: lucide.Shield()}).Grow(1)
						countdown := s.Countdown()
						text := "获取验证码"
						if countdown > 0 {
							text = fmt.Sprintf("%ds", countdown)
						}
						if action.Button(c, text, action.ButtonProps{Size: theme.Small}).Clicked() && countdown == 0 {
							s.SendCode()
						}
					})
					if action.Button(c, "登录", action.ButtonProps{Variant: action.Primary}).Clicked() {
						s.LoginWithCode()
					}
				} else {
					url, status := s.QRCode()
					if url == "" {
						if action.Button(c, "生成登录二维码", action.ButtonProps{Variant: action.Primary}).Clicked() {
							s.StartQRLogin()
						}
						label(c, "使用小宇宙 App 扫码登录", true)
					} else {
						ui.Row(c).Justify(ui.Center).Children(func() {
							code.QRCode(c, url, code.QRCodeProps{Size: 200})
						})
						switch status {
						case "SCANNED":
							label(c, "已扫描，请在手机上确认", true)
						case "EXPIRED":
							label(c, "二维码已过期，请重新生成", true)
							if action.Button(c, "重新生成", action.ButtonProps{}).Clicked() {
								s.StartQRLogin()
							}
						default:
							label(c, "请使用小宇宙 App 扫码", true)
						}
					}
				}
			})
			if msg := s.Message(); msg != "" {
				display.Text(c, msg, display.TextProps{Type: display.TextWarning}).LineHeight(1.5)
			}
			label(c, "登录即表示你已阅读并同意原项目的使用声明", true)
			label(c, "版本 "+bridge.APP_VERSION, true)
		})
	})
	_ = page
}

func (s *State) appLogo(c *ui.Context, size float32) bool {
	// A simple letter mark keeps the login screen lightweight and theme aware.
	tk := theme.TokensOf(c)
	mark := ui.Box(c).Size(size, size).Radius(size / 4).Background(tk.Primary).Center()
	mark.Children(func() {
		ui.Text(c, "h").FontSize(size * 0.55).TextColor(tk.PrimaryForeground).Bold()
	})
	return false
}
