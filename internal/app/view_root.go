package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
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
	// Corner toasts are gone; the state is drained so it cannot pile up.
	_ = s.ConsumeToast()

	app := ui.Column(c).Fill().Background(tk.BgLayout)
	// Every popup gets the same frosted glass: the page behind it is blurred
	// as a whole, which reads far more quietly than a flat dim.
	if s.OverlayOpen() {
		app.Blur(18)
	}
	app.Children(func() {
		titleBar(c, s)
		if s.Route() == RouteLogin || !s.LoggedIn() {
			loginPage(c, s)
		} else {
			ui.Row(c).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				sidebar(c, s)
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Children(func() {
					contentCard(c, s)
				})
			})
			// The player bar spans the whole window, so its left edge lines up
			// with the sidebar instead of starting inside the content card.
			playerBar(c, s)
		}
		expandedPlayer(c, s)
		modalHost(c, s)
		playlistDrawer(c, s)
		webLoginOverlay(c, s)
	})
	s.ReportPlayback()
}

// titleBar keeps only the essentials: navigation arrows on the left, one
// large search field in the middle, and the account controls on the right.
func titleBar(c *ui.Context, s *State) {
	bar := c.TitleBar()
	height := float32(52)
	if bar.Height > 52 {
		height = bar.Height
	}
	inset := float32(8)
	if bar.Left > 0 {
		inset = max(bar.Left+8, 84) - 6
	}
	ui.Row(c).Height(height).Shrink(0).AlignItems(ui.Center).Padding(0, 14, 0, inset).DragWindow().Children(func() {
		ui.Row(c).Grow(1).Basis(0).Gap(2).AlignItems(ui.Center).Justify(ui.Start).Children(func() {
			iconButton(c, "back", lucide.ArrowLeft(), "后退", s.Back, false, !s.CanBack())
			iconButton(c, "forward", lucide.ArrowRight(), "前进", s.Forward, false, !s.CanForward())
		})

		if s.LoggedIn() {
			searchBox(c, s)
		} else {
			ui.Box(c).Grow(1).Basis(0)
		}

		ui.Row(c).Grow(1).Basis(0).Gap(10).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if s.LoggedIn() {
				titleAvatar(c, s)
				iconButton(c, "title-settings", lucide.Settings(), "设置", func() {
					s.Navigate(RouteSetting, "", "")
				}, s.Route() == RouteSetting)
			}
		})
	})
}

// sidebar is the floating icon rail from the reference client: hover shows
// the section name and the active item has a warm brand pill.
func sidebar(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(64).Shrink(0).Padding(6, 8).Gap(6).AlignItems(ui.Center).Justify(ui.Start).Children(func() {
		ui.Column(c).Width(48).Padding(6).Gap(6).Radius(14).AlignItems(ui.Center).
			Background(tk.BgContainer).Border(1, tk.Border).Shadow(0, 8, 24, -6, ui.RGBA(0, 0, 0, 0.18)).Children(func() {
			railItem(c, s, RouteHome, lucide.House(), "首页")
			railItem(c, s, RouteSubscription, lucide.Rss(), "订阅")
			railItem(c, s, RouteFavorites, lucide.Bookmark(), "收藏")
			railItem(c, s, RoutePicks, lucide.Sparkles(), "精选")
		})
		ui.Box(c).Grow(1).Basis(0)
	})
}

func railItem(c *ui.Context, s *State, r Route, icon *ui.SVG, text string) {
	tk := theme.TokensOf(c)
	active := s.Route() == r
	b := ui.ButtonBase(c.Key("rail-"+string(r))).Size(36, 36).Radius(10).Center().
		Cursor(ui.CursorPointer).Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Colors: true})
	switch {
	case active:
		b.Background(tk.Yellow.Alpha(0.22)).TextColor(tk.YellowActive)
	case b.Hovered():
		b.Background(tk.FillSecondary).TextColor(tk.Text)
	default:
		b.TextColor(tk.TextSecondary)
	}
	if b.Clicked() {
		s.Navigate(r, "", "")
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(18)
	})
	overlay.Tooltip(c, b, text, overlay.TooltipProps{Placement: overlay.Right})
}

// searchBox is the single, centered search entry; typing opens the results
// page immediately and loads after a short debounce.
func searchBox(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	ui.Row(c).Width(420).Height(36).PaddingX(13).Gap(8).AlignItems(ui.Center).
		Radius(18).Background(tk.FillQuaternary).Border(1, tk.Border).
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Colors: true}).Children(func() {
		ui.Icon(c, lucide.Search()).FontSize(15).TextColor(tk.TextTertiary)
		in := ui.TextInputBase(c.Key("global-search"), &s.keyword).Grow(1).FocusRing(false).
			Placeholder("搜索节目、单集或用户").PlaceholderColor(tk.TextPlaceholder).FontSize(13)
		if in.Changed() {
			s.SearchLive()
		}
		if in.Submitted() {
			s.Search(s.keyword)
		}
		if s.SearchLoading() {
			feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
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
		// The scroll area must own the remaining height; otherwise its viewport
		// grows with the content and the wheel has nothing to scroll.
		area := layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true, State: &s.contentScroll}, func() {
			ui.Column(c).Key(pageKey(s)).FillWidth().Padding(22).Gap(16).Transition(pageFade).Children(func() {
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
		}).Grow(1).Basis(0).MinHeight(0)
		if b := area.Bounds(); b.H > 0 {
			s.viewTop, s.viewBottom, s.viewW = b.Y, b.Y+b.H, b.W
		}
	})
}

func firstRune(v string) string {
	for _, r := range v {
		return string(r)
	}
	return "?"
}
