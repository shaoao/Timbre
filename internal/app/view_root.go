package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
)

// Root is the single view of the native window. MyGo calls it for every
// frame; all persistent state lives in State.
func (s *State) Root(c *ui.Context) {
	s.SetContext(c)
	applyTheme(c, s)
	tk := theme.TokensOf(c)

	ui.Column(c).Fill().Background(tk.BgLayout).Children(func() {
		titleBar(c, s)
		if s.Route() == RouteLogin || !s.LoggedIn() {
			loginPage(c, s)
		} else {
			ui.Row(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
				sideNav(c, s)
				contentCard(c, s)
			})
			playerBar(c, s)
		}
		modalHost(c, s)
		expandedPlayer(c, s)
		playlistDrawer(c, s)
		feedback.ToastHost(c, feedback.ToastHostProps{})
	})
	s.ReportPlayback()
}

func titleBar(c *ui.Context, s *State) {
	bar := c.TitleBar()
	height := float32(38)
	if bar.Height > 0 {
		height = bar.Height
	}
	inset := float32(8)
	if bar.Left > 0 {
		inset = max(bar.Left+8, 84) - 6
	}
	ui.Row(c).Height(height).Shrink(0).AlignItems(ui.Center).Padding(0, 10, 0, inset).DragWindow().Children(func() {
		ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
			iconButton(c, "back", lucide.ArrowLeft(), "后退", s.Back, false)
			iconButton(c, "forward", lucide.ArrowRight(), "前进", s.Forward, false)
		})
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
			if msg := s.Message(); msg != "" {
				display.Text(c, msg, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(12)
			}
		})
		if s.LoggedIn() {
			if action.Button(c, "更新内容", action.ButtonProps{Variant: action.Text, Size: theme.Small}).Clicked() {
				s.OpenChangelog()
			}
			user := s.CurrentUser()
			if action.Button(c, "我的", action.ButtonProps{Variant: action.Text, Size: theme.Small}).Clicked() {
				s.Navigate(RouteProfile, "", user.UID)
			}
			if user.Avatar.Picture.PicURL != "" {
				cover(c, "title-avatar", user.Avatar.Picture.PicURL, 24)
			}
		}
	})
}

func sideNav(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(210).Shrink(0).Background(tk.BgContainerSecondary).Border(1, tk.Border).Children(func() {
		ui.Row(c).Height(52).Shrink(0).Padding(10, 10).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Box(c).Size(28, 28).Radius(8).Background(tk.Primary).Center().Children(func() {
				ui.Text(c, "h").TextColor(tk.PrimaryForeground).Bold()
			})
			display.Text(c, "Timbre", display.TextProps{Strong: true}).FontSize(17)
		})
		keyword := s.Keyword()
		if field.Input(c, &keyword, field.InputProps{
			Placeholder: "搜索播客", Prefix: lucide.Search(), Size: theme.Small,
		}).Submitted() {
			s.SetKeyword(keyword)
			s.Search(keyword)
			s.Navigate(RouteSearch, "", "")
		}
		ui.Scroll(c).Grow(1).Basis(0).Children(func() {
			items := []display.ListItem{
				{Key: string(RouteHome), Label: "发现", Icon: lucide.Compass()},
				{Key: string(RouteSearch), Label: "搜索", Icon: lucide.Search()},
				{Key: "sep-1", Divider: true},
				{Key: string(RouteSubscription), Label: "我的订阅", Icon: lucide.Headphones()},
				{Key: string(RouteFavorites), Label: "我的收藏", Icon: lucide.Heart()},
				{Key: string(RoutePicks), Label: "往日精选", Icon: lucide.Sparkles()},
				{Key: "sep-2", Divider: true},
				{Key: string(RouteProfile), Label: "个人主页", Icon: lucide.User()},
				{Key: string(RouteSetting), Label: "设置", Icon: lucide.Settings()},
				{Key: string(RouteAbout), Label: "关于", Icon: lucide.Info()},
			}
			if key := display.List(c, display.ListProps{Items: items, Active: string(s.Route()), Variant: display.ListFilled}); key != "" {
				s.Navigate(Route(key), "", "")
			}
		})
		ui.Row(c).Height(34).Shrink(0).Padding(10).AlignItems(ui.Center).Children(func() {
			label(c, "v"+bridge.APP_VERSION, true)
		})
	})
}

func contentCard(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Margin(8, 8, 8, 0).
		Radius(tk.BorderRadiusLG).Background(tk.BgContainer).Border(1, tk.Border).Clip().Children(func() {
		layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
			ui.Column(c).Padding(20).Gap(12).Children(func() {
				switch s.Route() {
				case RouteHome:
					homePage(c, s)
				case RouteSearch:
					searchPage(c, s)
				case RouteSubscription:
					subscriptionPage(c, s)
				case RouteFavorites:
					favoritesPage(c, s)
				case RoutePodcast:
					podcastPage(c, s)
				case RouteProfile:
					profilePage(c, s)
				case RouteSetting:
					settingsPage(c, s)
				case RouteAbout:
					aboutPage(c, s)
				case RoutePicks:
					picksPage(c, s)
				default:
					homePage(c, s)
				}
			})
		})
	})
}
