package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// pageFade cross-fades one section into the next with a short upward drift,
// so switching tabs feels like the reference client instead of a hard cut.
var pageFade = ui.ElementTransition{
	Duration:     220 * time.Millisecond,
	Ease:         ui.CubicBezier(0.32, 0.72, 0, 1),
	ExitDuration: 140 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.4, 0, 1, 1),
	Enter:        &ui.Motion{Opacity: 0, Y: 8},
	Exit:         &ui.Motion{Opacity: 0, Y: -6},
}

func pageKey(s *State) string {
	uid := ""
	if s.Route() == RouteProfile {
		uid = s.ViewingUID()
	}
	return fmt.Sprintf("%s|%s|%s", s.Route(), s.PID(), uid)
}

// Root is the single view of the native window. MyGo calls it for every
// frame; all persistent state lives in State.
func (s *State) Root(c *ui.Context) {
	s.SetContext(c)
	applyTheme(c, s)
	tk := theme.TokensOf(c)

	ui.Column(c).Fill().Background(tk.BgLayout).Children(func() {
		if msg := s.ConsumeToast(); msg != "" {
			feedback.ShowToast(c, feedback.ToastProps{Title: msg})
		}
		titleBar(c, s)
		if s.Route() == RouteLogin || !s.LoggedIn() {
			loginPage(c, s)
		} else {
			contentCard(c, s)
			playerBar(c, s)
		}
		expandedPlayer(c, s)
		modalHost(c, s)
		playlistDrawer(c, s)
		webLoginOverlay(c, s)
		feedback.ToastHost(c, feedback.ToastHostProps{})
	})
	s.ReportPlayback()
}

// titleBar mirrors the original client: back/forward on the left, the section
// tabs in the middle, then search, the signed-in avatar and the settings gear.
func titleBar(c *ui.Context, s *State) {
	bar := c.TitleBar()
	height := float32(44)
	if bar.Height > 44 {
		height = bar.Height
	}
	inset := float32(8)
	if bar.Left > 0 {
		inset = max(bar.Left+8, 84) - 6
	}
	ui.Row(c).Height(height).Shrink(0).AlignItems(ui.Center).Padding(0, 12, 0, inset).DragWindow().Children(func() {
		ui.Row(c).Grow(1).Basis(0).Gap(2).AlignItems(ui.Center).Justify(ui.Start).Children(func() {
			iconButton(c, "back", lucide.ArrowLeft(), "后退", s.Back, false, !s.CanBack())
			iconButton(c, "forward", lucide.ArrowRight(), "前进", s.Forward, false, !s.CanForward())
		})

		if s.LoggedIn() {
			ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
				navItem(c, s, RouteHome, "首页")
				navItem(c, s, RouteSubscription, "订阅")
				navItem(c, s, RouteFavorites, "收藏")
			})
		}

		ui.Row(c).Grow(1).Basis(0).Gap(10).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if s.LoggedIn() {
				searchBox(c, s)
				// The avatar is the account entry; the gear beside it opens the
				// settings page, as the reference client does.
				titleAvatar(c, s)
				iconButton(c, "title-settings", lucide.Settings(), "设置", func() {
					s.Navigate(RouteSetting, "", "")
				}, s.Route() == RouteSetting)
			}
		})
	})
}

func navItem(c *ui.Context, s *State, r Route, text string) {
	tk := theme.TokensOf(c)
	active := s.Route() == r
	b := ui.ButtonBase(c.Key("nav-" + string(r))).Height(30).PaddingX(12).Radius(8).Cursor(ui.CursorPointer)
	if active {
		b.Background(tk.FillSecondary).TextColor(tk.Text)
	} else {
		b.TextColor(tk.TextSecondary)
	}
	if b.Clicked() {
		s.Navigate(r, "", "")
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(13).FontWeight(500).SingleLine()
	})
}

// searchBox keeps the compact Lobe input look without the focus-ring
// transition that makes native typing feel laggy.
func searchBox(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Row(c).Width(190).Height(30).PaddingX(10).Gap(6).AlignItems(ui.Center).
		Radius(8).Background(tk.FillQuaternary).Border(1, tk.Border).Children(func() {
		ui.Icon(c, lucide.Search()).FontSize(13).TextColor(tk.TextTertiary)
		// Bind the real field: a per-frame local copy loses every keystroke.
		in := ui.TextInputBase(c, &s.keyword).Grow(1).FocusRing(false).Placeholder("搜索").
			PlaceholderColor(tk.TextPlaceholder).FontSize(12)
		if in.Submitted() {
			s.Search(s.keyword)
			s.Navigate(RouteSearch, "", "")
		}
	})
}

func titleAvatar(c *ui.Context, s *State) {
	user := s.CurrentUser()
	b := ui.ButtonBase(c.Key("title-avatar-btn")).Size(30, 30).Radius(15).Cursor(ui.CursorPointer)
	b.Children(func() {
		if user.Avatar.Picture.PicURL != "" {
			roundCover(c, "title-avatar", user.Avatar.Picture.PicURL, 28)
		} else {
			ui.Box(c).Size(28, 28).Radius(14).Background(theme.TokensOf(c).FillSecondary).Center().Children(func() {
				ui.Text(c, firstRune(user.Nickname)).FontSize(12).Bold()
			})
		}
	})
	if b.Clicked() {
		s.Navigate(RouteProfile, "", user.UID)
	}
}

func contentCard(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Column(c).Grow(1).Basis(0).MinHeight(0).MinWidth(0).Margin(8).
		Radius(tk.BorderRadiusLG).Background(tk.BgContainer).Border(1, tk.Border).Clip().Children(func() {
		layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
			ui.Column(c).Key(pageKey(s)).FillWidth().Padding(24).Gap(14).Transition(pageFade).Children(func() {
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

func firstRune(v string) string {
	for _, r := range v {
		return string(r)
	}
	return "?"
}
