package app

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/player"
)

var playbackSpeeds = []float64{0.5, 0.75, 1, 1.25, 1.5, 2, 3}

var (
	htmlAnchorRE = regexp.MustCompile(`(?s)<a [^>]*>(.*?)</a>`)
	htmlTagRE    = regexp.MustCompile(`<[^>]+>`)
	blankRunRE   = regexp.MustCompile(`\n{3,}`)
)

var (
	popTransition = ui.ElementTransition{Duration: 160 * time.Millisecond, Colors: true}
)

// playerBar is the compact player at the bottom of the window, tinted with
// the colour of the current cover and following Xiaoyuzhou's proportions.
func playerBar(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	item := s.player.Current()
	if item.EID == "" {
		return
	}
	ep := s.CurrentEpisode()
	accent := episodeAccent(ep, podcastTint(ep, tk.Yellow9))
	duration := max(s.player.Duration(), float64(item.Duration))

	ui.Column(c).Shrink(0).Background(tk.BgContainer).Border(1, tk.Border).Children(func() {
		// The hairline progress rail sits on the very top edge.
		ui.Row(c).Height(10).Shrink(0).Children(func() {
			pos := s.player.Position()
			if accentSlider(c, &pos, 0, max(duration, 1), accent, 10, 0).Changed() {
				s.player.Seek(pos)
			}
		})
		ui.Row(c).Height(76).Padding(6, 14).Gap(16).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Width(292).Shrink(0).Gap(10).AlignItems(ui.Center).Children(func() {
				info := ui.ButtonBase(c.Key("player-info")).Grow(1).Basis(0).MinWidth(0).Row().
					Gap(10).AlignItems(ui.Center).Justify(ui.Start).Radius(8).Cursor(ui.CursorPointer)
				info.Children(func() {
					cover(c, "player-cover", item.Cover, 46)
					ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
						display.Text(c, item.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(13)
						if s.player.Err() != "" {
							display.Text(c, "播放失败，点击重试", display.TextProps{Rows: 1}).FontSize(11).TextColor(tk.Error)
						} else {
							label(c, item.Podcast, true)
						}
					})
				})
				if info.Clicked() {
					if s.player.Err() != "" {
						retry := item
						s.goDo(func() {
							if err := s.player.Load(retry, 0); err == nil {
								s.player.Play()
							}
						})
					} else {
						s.SetPlayerExpanded(true)
					}
				}
				iconButton(c, "fav", lucide.Heart(), "收藏", func() { s.ToggleFavorite(ep) }, ep.IsFavorited)
			})

			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
				pos := s.player.Position()
				if accentSlider(c, &pos, 0, max(duration, 1), accent, 14, 0).Changed() {
					s.player.Seek(pos)
				}
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
					label(c, formatDuration(s.player.Position()), true)
					label(c, formatDuration(duration), true)
				})
				ui.Row(c).Gap(18).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					barIcon(c, "b-prev", lucide.SkipBack(), "上一集", 15, tk.TextSecondary, func() { s.PlaySibling(-1) })
					barIcon(c, "b-back15", lucide.RotateCcw(), "后退 15 秒", 14, tk.TextSecondary, func() { s.player.Skip(-15) })
					playPill(c, s, accent)
					barIcon(c, "b-next", lucide.SkipForward(), "下一集", 15, tk.TextSecondary, func() { s.PlaySibling(1) })
					barIcon(c, "b-fwd30", lucide.RotateCw(), "前进 30 秒", 14, tk.TextSecondary, func() { s.player.Skip(30) })
				})
			})

			ui.Row(c).Width(248).Shrink(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				speedMenu(c, s, accent)
				volumeFlyout(c, s, accent)
				barIcon(c, "b-playlist", lucide.ListMusic(), "播放列表", 17, tk.TextSecondary, s.TogglePlaylist)
				barIcon(c, "b-expand", lucide.Maximize2(), "展开播放器", 16, accent, func() { s.SetPlayerExpanded(true) })
			})
		})
	})
}

func playPill(c *ui.Context, s *State, accent ui.Color) {
	b := ui.ButtonBase(c.Key("b-toggle")).Size(40, 40).Radius(20).Background(accent).
		Center().Cursor(ui.CursorPointer).Transition(popTransition).Label("播放或暂停").
		Shadow(0, 4, 14, 0, accent.Alpha(0.35))
	b.Children(func() {
		icon := lucide.Play()
		if s.player.IsPlaying() {
			icon = lucide.Pause()
		}
		ui.Icon(c, icon).FontSize(18).TextColor(ui.Hex("#141414"))
	})
	if b.Clicked() {
		s.player.Toggle()
	}
}

// barIcon is a quiet icon control that warms up with the cover colour.
func barIcon(c *ui.Context, key any, icon *ui.SVG, title string, size float32, color ui.Color, onClick func()) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(size+18, size+18).Radius((size + 18) / 2).
		Center().Cursor(ui.CursorPointer).Transition(popTransition).Label(title)
	if b.Hovered() {
		b.Background(color.Alpha(0.12))
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(size).TextColor(color)
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
	return b
}

// accentSlider draws a slim progress rail in an arbitrary colour, since the
// library slider only paints the theme accent.
func accentSlider(c *ui.Context, value *float64, lo, hi float64, accent ui.Color, height, pad float32) ui.Element {
	s := ui.SliderBase(c, value, lo, hi).Height(height).PaddingX(pad).FillWidth().Cursor(ui.CursorPointer)
	frac := float32(0)
	if hi > lo {
		frac = float32(math.Min(math.Max((*value-lo)/(hi-lo), 0), 1))
	}
	tk := theme.TokensOf(c)
	s.Draw(func(pt *ui.Painter, r ui.Rect) {
		x0, w := r.X+pad, r.W-2*pad
		cy := r.Y + r.H/2
		x := x0 + w*frac
		track := accent.Alpha(0.18)
		pt.Fill(ui.Rect{X: x0, Y: cy - 1.5, W: w, H: 3}, track, 1.5)
		pt.Fill(ui.Rect{X: x0, Y: cy - 1.5, W: x - x0, H: 3}, accent, 1.5)
		pt.Fill(ui.Rect{X: x - 4, Y: cy - 4, W: 8, H: 8}, tk.BgContainer, 4)
		pt.Fill(ui.Rect{X: x - 3, Y: cy - 3, W: 6, H: 6}, accent, 3)
	})
	return s
}

func speedLabel(v float64) string {
	text := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(text, ".") {
		text += ".0"
	}
	return text + "x"
}

// speedMenu is the narrow, fade-in rate picker above the player bar.
func speedMenu(c *ui.Context, s *State, accent ui.Color) {
	speedMenuWith(c, s, accent, overlay.Top)
}

func speedMenuWith(c *ui.Context, s *State, accent ui.Color, placement overlay.Placement) {
	tk := theme.TokensOf(c)
	rate := s.player.Rate()
	anchor := ui.ButtonBase(c.Key("b-speed")).Height(28).PaddingX(9).Radius(8).
		Row().Gap(4).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label("倍速").
		Background(tk.FillQuaternary).Border(1, tk.Border).Transition(popTransition)
	anchor.Children(func() {
		display.Text(c, speedLabel(rate), display.TextProps{}).FontSize(12)
		ui.Icon(c, lucide.ChevronDown()).FontSize(11).TextColor(tk.TextTertiary)
	})
	open := s.speedOpen
	if anchor.Clicked() {
		open = !open
	}
	ui.PopoverBase(c, anchor, &open, func(panel ui.Element) {
		panel.Width(96).Padding(6).Radius(12).Background(tk.BgElevated).Border(1, tk.Border).
			Transition(motion.Toward(motion.Popup(), placementSide(placement)))
		if placement == overlay.Bottom {
			panel.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(8, 0, 0, 0)
		} else {
			panel.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 8, 0)
		}
		panel.AttachedOrigin()
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			ui.Column(c).Gap(1).Children(func() {
				for _, speed := range playbackSpeeds {
					active := math.Abs(rate-speed) < 0.001
					row := ui.ButtonBase(c.Key("speed-" + speedLabel(speed))).FillWidth().Height(28).
						PaddingX(8).Radius(7).AlignItems(ui.Center).Justify(ui.Start).
						Cursor(ui.CursorPointer).Transition(popTransition)
					switch {
					case active:
						row.Background(accent.Alpha(0.18)).TextColor(accent)
					case row.Hovered():
						row.Background(tk.FillSecondary)
					}
					row.Children(func() {
						display.Text(c, speedLabel(speed), display.TextProps{}).FontSize(12)
					})
					if row.Clicked() {
						s.SetSpeed(speed)
						open = false
					}
				}
			})
		})
	})
	s.speedOpen = open
}

func placementSide(p overlay.Placement) motion.Side {
	if p == overlay.Bottom {
		return motion.Bottom
	}
	return motion.Top
}

// volumeFlyout shows the vertical volume rail while the speaker is hovered.
func volumeFlyout(c *ui.Context, s *State, accent ui.Color) {
	tk := theme.TokensOf(c)
	volume := s.player.Volume()
	icon := lucide.Volume2()
	if volume < 0.05 {
		icon = lucide.VolumeX()
	}
	anchor := barIcon(c, "b-volume", icon, "音量", 17, tk.TextSecondary, nil)
	kept := s.volumeHot
	s.volumeHot = false
	open := s.volumeOpen
	if anchor.Hovered() {
		open = true
		s.volumeLeaveAt = time.Time{}
	} else if open && !kept {
		if s.volumeLeaveAt.IsZero() {
			s.volumeLeaveAt = time.Now().Add(320 * time.Millisecond)
			time.AfterFunc(320*time.Millisecond, s.invalidate)
		} else if time.Now().After(s.volumeLeaveAt) {
			open = false
			s.volumeLeaveAt = time.Time{}
		}
	} else if kept {
		s.volumeLeaveAt = time.Time{}
	}
	ui.PopoverBase(c, anchor, &open, func(panel ui.Element) {
		panel.Width(50).Height(168).Padding(8).Radius(14).Background(tk.BgElevated).Border(1, tk.Border).
			AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 8, 0).AttachedOrigin().
			Transition(motion.Toward(motion.Popup(), motion.Top))
		tk.Elevate(panel, theme.BoxShadowSecondary)
		panel.Children(func() {
			ui.Column(c).FillWidth().FillHeight().AlignItems(ui.Center).Gap(6).Children(func() {
				v := volume * 100
				bar := ui.SliderBase(c, &v, 0, 100).Width(20).Height(116).Vertical().Cursor(ui.CursorPointer)
				frac := float32(math.Min(math.Max(v/100, 0), 1))
				bar.Draw(func(pt *ui.Painter, r ui.Rect) {
					x := r.X + r.W/2
					y0, h := r.Y+6, r.H-12
					y := y0 + h*(1-frac)
					pt.Fill(ui.Rect{X: x - 1.5, Y: y0, W: 3, H: h}, accent.Alpha(0.18), 1.5)
					pt.Fill(ui.Rect{X: x - 1.5, Y: y, W: 3, H: y0 + h - y}, accent, 1.5)
					pt.Fill(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, accent, 5)
				})
				if bar.Changed() {
					s.player.SetVolume(v / 100)
				}
				display.Text(c, fmt.Sprintf("%d", int(math.Round(v))), display.TextProps{}).
					FontSize(10).TextColor(tk.TextTertiary)
				if panel.Hovered() {
					s.volumeHot = true
					s.volumeLeaveAt = time.Time{}
					open = true
				}
			})
		})
	})
	s.volumeOpen = open
}

// playerFade slides the full-screen player up in a single soft motion.
var playerFade = ui.ElementTransition{
	Duration:     280 * time.Millisecond,
	Ease:         ui.CubicBezier(0.22, 0.8, 0.2, 1),
	ExitDuration: 170 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.4, 0, 1, 1),
	Enter:        &ui.Motion{Opacity: 0, YPercent: 4},
	Exit:         &ui.Motion{Opacity: 0, YPercent: 6},
}

var subtitlesScroll = ui.Animation{
	Duration: 480 * time.Millisecond,
	Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
}

// expandedPlayer is the full-screen listening room from the reference: the
// cover and transport on the left, and subtitles, comments or shownotes on
// the right, all washed in the cover's own colour.
func expandedPlayer(c *ui.Context, s *State) {
	if !s.PlayerExpanded() {
		return
	}
	item := s.player.Current()
	if item.EID == "" {
		return
	}
	tk := theme.TokensOf(c)
	ep := s.CurrentEpisode()
	accent := episodeAccent(ep, podcastTint(ep, tk.Yellow9))

	bg := ui.Hex("#0C0C0F")
	panel := ui.Hex("#16161C")
	line := ui.Hex("#2B2B33")
	title := ui.Hex("#F7F7FA")
	muted := ui.Hex("#9B9BA6")
	if !tk.Dark {
		bg = ui.Hex("#F8F5EF")
		panel = ui.Hex("#FFFFFF")
		line = ui.Hex("#E8E1D4")
		title = ui.Hex("#1B1B1F")
		muted = ui.Hex("#6E6A63")
	}

	ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(60).
		Background(bg).Transition(playerFade).Children(func() {
		// A blurred copy of the cover and an accent wash build the room.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(-2).PassThrough().Children(func() {
			netimage.Image(c.Key("p-backdrop"), item.Cover).Fill().Blur(80).Opacity(0.20)
		})
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(-1).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 155, Stops: []ui.GradientStop{
				{Color: accent.Alpha(0.42), At: 0},
				{Color: bg.Alpha(0.86), At: 0.55},
				{Color: bg, At: 1},
			}})

		ui.Column(c).Fill().Padding(10, 26, 18, 26).Children(func() {
			playerTopBar(c, s, accent, title, muted)

			ui.Row(c).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).Gap(34).
				Padding(6, 10, 0, 10).Children(func() {
				playerLeft(c, s, item, accent, title, muted, line)
				playerRight(c, s, ep, accent, title, muted, panel, line)
			})
		})
	})
}

func playerTopBar(c *ui.Context, s *State, accent, title, muted ui.Color) {
	ui.Row(c).Height(42).Shrink(0).Padding(0, 0, 0, 70).AlignItems(ui.Center).
		DragWindow().Children(func() {
		ui.Row(c).Grow(1).Basis(0).Gap(8).AlignItems(ui.Center).Children(func() {
			display.Text(c, "正在播放", display.TextProps{}).FontSize(12).TextColor(muted)
			if live := s.LiveCount(); live != "" {
				livePill(c, live+" 人在听", accent, title)
			}
		})
		// The drag pill gives the whole window a handle; a double click still
		// maximizes it, as on a title bar.
		ui.Box(c).Width(64).Height(6).Radius(3).Background(title.Alpha(0.28)).DragWindow()
		ui.Row(c).Grow(1).Basis(0).Gap(6).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			speedMenuWith(c, s, accent, overlay.Bottom)
			barIcon(c, "p-list", lucide.ListMusic(), "播放列表", 16, title, s.TogglePlaylist)
			barIcon(c, "p-close", lucide.ChevronDown(), "收起", 20, title, func() { s.SetPlayerExpanded(false) })
		})
	})
}

// playerLeft is the artwork half: cover, metadata, transport, volume and the
// three panel switches ("字幕 / 评论 / 简介") that the request wanted placed on
// the cover.
func playerLeft(c *ui.Context, s *State, item player.Item, accent, title, muted, line ui.Color) {
	ui.Column(c).Width(384).Shrink(0).MinHeight(0).Gap(14).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Shrink(0).Radius(18).Shadow(0, 26, 64, -8, ui.RGBA(0, 0, 0, 0.5)).Children(func() {
			cover(c, "big-cover", item.Cover, 286)
			// Two round shortcuts sit on the artwork itself, as requested:
			// comments and the episode intro both switch the right panel.
			ui.Row(c).Absolute().Bottom(12).Right(12).Gap(6).Children(func() {
				coverAction(c, s, "cover-comments", lucide.MessageCircle(), "评论", 1, accent)
				coverAction(c, s, "cover-notes", lucide.AlignLeft(), "简介", 2, accent)
			})
		})

		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
				display.Text(c, item.Title, display.TextProps{Strong: true}).FontSize(23).LineHeight(1.2)
				display.Text(c, item.Podcast, display.TextProps{}).FontSize(13).TextColor(muted)
			})
			ep := s.CurrentEpisode()
			barIcon(c, "p-fav", lucide.Heart(), "收藏", 19, accentOrMuted(ep.IsFavorited, accent, muted), func() {
				s.ToggleFavorite(ep)
			})
			barIcon(c, "p-more", lucide.Info(), "单集详情", 18, muted, func() { s.OpenEpisode(item.EID) })
		})

		pos := s.player.Position()
		duration := max(s.player.Duration(), 1)
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			if accentSlider(c, &pos, 0, duration, accent, 16, 0).Changed() {
				s.player.Seek(pos)
			}
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
				label(c, formatDuration(s.player.Position()), true)
				label(c, formatDuration(duration), true)
			})
		})

		ui.Row(c).FillWidth().Gap(20).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			barIcon(c, "p-shuffle", lucide.Shuffle(), "随机播放", 17, muted, func() { s.PlaySibling(1) })
			barIcon(c, "p-prev", lucide.SkipBack(), "上一集", 22, title, func() { s.PlaySibling(-1) })
			playCircle(c, s, accent)
			barIcon(c, "p-next", lucide.SkipForward(), "下一集", 22, title, func() { s.PlaySibling(1) })
			barIcon(c, "p-repeat", lucide.Repeat(), "循环播放", 17, muted, func() { s.PlaySibling(1) })
		})

		// Volume, as in the reference page: a slim rail under the transport.
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			icon := lucide.Volume2()
			if s.player.Volume() < 0.05 {
				icon = lucide.VolumeX()
			}
			ui.Icon(c, icon).FontSize(16).TextColor(muted)
			v := s.player.Volume() * 100
			if accentSlider(c, &v, 0, 100, accent, 16, 0).Changed() {
				s.player.SetVolume(v / 100)
			}
		})

		ui.Row(c).FillWidth().Gap(8).Padding(10, 0, 0, 0).Children(func() {
			panelTab(c, s, 0, lucide.Captions(), "字幕", accent, muted, line)
			panelTab(c, s, 1, lucide.MessageCircle(), fmt.Sprintf("评论 %d", s.CurrentEpisode().CommentCount), accent, muted, line)
			panelTab(c, s, 2, lucide.AlignLeft(), "简介", accent, muted, line)
		})
	})
}

func accentOrMuted(active bool, accent, muted ui.Color) ui.Color {
	if active {
		return accent
	}
	return muted
}

func panelTab(c *ui.Context, s *State, tab int, icon *ui.SVG, text string, accent, muted, line ui.Color) {
	active := s.PlayerTab() == tab
	b := ui.ButtonBase(c.Key(fmt.Sprintf("ptab-%d", tab))).Height(30).PaddingX(12).Radius(15).
		Row().Gap(5).AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Colors: true})
	switch {
	case active:
		b.Background(accent.Alpha(0.2)).TextColor(accent)
	case b.Hovered():
		b.Background(muted.Alpha(0.12)).TextColor(muted)
	default:
		b.Border(1, line).TextColor(muted)
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(13)
		display.Text(c, text, display.TextProps{}).FontSize(12)
	})
	if b.Clicked() {
		s.SetPlayerTab(tab)
	}
}

// playerRight holds the switchable panel: subtitles follow the playhead,
// comments load the moment the sheet opens, and shownotes keep their markdown.
func playerRight(c *ui.Context, s *State, ep api.Episode, accent, title, muted, panel, line ui.Color) {
	ui.Column(c).Grow(1).Basis(0).MinHeight(0).MinWidth(0).Padding(18, 20).Gap(12).
		Radius(20).Background(panel.Alpha(0.96)).Border(1, line).Children(func() {
		tab := s.PlayerTab()
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			name := "字幕"
			switch tab {
			case 1:
				name = fmt.Sprintf("评论 %d", ep.CommentCount)
			case 2:
				name = "单集简介"
			}
			display.Text(c, name, display.TextProps{Strong: true}).FontSize(17).TextColor(title)
			if tab == 0 {
				if _, kind, _ := s.Transcript(); kind != "" {
					label(c, kind+" · 跟随播放", true)
				}
			}
			ui.Box(c).Grow(1)
			if live := s.LiveCount(); live != "" {
				livePill(c, live+" 人在听", accent, title)
			}
			if tab == 1 {
				s.mu.RLock()
				stale := s.commentEID != ep.EID
				s.mu.RUnlock()
				if stale {
					s.LoadComments(ep.EID)
				}
				before := s.commentSort
				action.Segmented(c, &s.commentSort, []string{"最热", "最新"}, action.SegmentedProps{})
				if s.commentSort != before {
					s.LoadComments(ep.EID)
				}
				barIcon(c, "p-refresh", lucide.RefreshCw(), "刷新", 15, muted, func() {
					s.LoadComments(ep.EID)
					s.LoadLiveCount(ep.EID)
				})
			}
		})

		ui.Column(c).Key(fmt.Sprintf("panel-%d", tab)).Grow(1).Basis(0).MinHeight(0).FillWidth().
			Transition(pageFade).Children(func() {
			switch tab {
			case 1:
				playerComments(c, s, ep, accent)
			case 2:
				playerShownotes(c, s, ep)
			default:
				playerSubtitles(c, s, accent, title, muted)
			}
		})
	})
}

func playerSubtitles(c *ui.Context, s *State, accent, title, muted ui.Color) {
	lines, _, loading := s.Transcript()
	if loading {
		ui.Column(c).FillWidth().Padding(40, 0).AlignItems(ui.Center).Gap(10).Children(func() {
			feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
			label(c, "正在匹配字幕…", true)
		})
		return
	}
	if len(lines) == 0 {
		emptyState(c, "暂时没有字幕", "这期节目还没有字幕，也缺少时间轴标记")
		return
	}
	pos := s.player.Position()
	idx := transcriptIndexAt(lines, pos)
	if s.player.IsPlaying() && idx != s.transcriptIndex {
		s.transcriptIndex = idx
		s.transcriptScroll.ScrollTo(0, max(0, float32(idx*62-150)), subtitlesScroll)
	}
	layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true, State: &s.transcriptScroll}, func() {
		ui.Column(c).FillWidth().Gap(4).Padding(0, 4).Children(func() {
			for i, line := range lines {
				active := i == idx
				row := ui.ButtonBase(c.Key(fmt.Sprintf("sub-%d", i))).FillWidth().Height(58).
					Padding(6, 10).Radius(10).AlignItems(ui.Center).Justify(ui.Start).
					Cursor(ui.CursorPointer).Transition(ui.ElementTransition{Duration: 260 * time.Millisecond, Colors: true})
				if active {
					row.Background(accent.Alpha(0.16)).TextColor(title)
				} else {
					row.TextColor(muted)
				}
				row.Children(func() {
					textColor := muted
					if active {
						textColor = title
					}
					display.Text(c, line.Text, display.TextProps{Rows: 2}).FontSize(activeFont(active)).
						LineHeight(1.45).TextColor(textColor)
				})
				if row.Clicked() {
					s.player.Seek(line.Start + 0.05)
					s.transcriptIndex = i
				}
			}
			ui.Row(c).FillWidth().Height(20)
		})
	}).Grow(1).Basis(0).MinHeight(0)
}

func activeFont(active bool) float32 {
	if active {
		return 17
	}
	return 14
}

// coverAction is a translucent shortcut drawn over the artwork.
func coverAction(c *ui.Context, s *State, key any, icon *ui.SVG, name string, tab int, accent ui.Color) {
	b := ui.ButtonBase(c.Key(key)).Size(32, 32).Radius(16).Center().Cursor(ui.CursorPointer).
		Label(name).Background(ui.RGBA(0, 0, 0, 0.42)).Transition(popTransition)
	if b.Hovered() {
		b.Background(accent.Alpha(0.92))
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(15).TextColor(ui.Hex("#FFFFFF"))
	})
	if b.Clicked() {
		s.SetPlayerTab(tab)
	}
}

func playerComments(c *ui.Context, s *State, ep api.Episode, accent ui.Color) {
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		placeholder := "写下你的评论…"
		if s.ReplyTo() != "" {
			placeholder = "回复评论…"
		}
		field.Input(c, &s.modalText, field.InputProps{Placeholder: placeholder}).Grow(1)
		if action.Button(c, "发送", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
			text := s.modalText
			s.mu.Lock()
			s.modalText = ""
			s.mu.Unlock()
			s.CreateComment(text, s.ReplyTo())
		}
	})
	layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
		if s.CommentsLoading() {
			ui.Column(c).FillWidth().Padding(40, 0).AlignItems(ui.Center).Gap(10).Children(func() {
				feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
			})
			return
		}
		comments := s.Comments()
		if len(comments) == 0 {
			emptyState(c, "还没有评论", "来说点什么吧")
			return
		}
		for i, cm := range comments {
			commentCard(c, s, fmt.Sprintf("cm-%s-%d", cm.ID, i), cm)
		}
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(10, 0).Children(func() {
			label(c, "— 已经到底了 —", true)
		})
	}).Grow(1).Basis(0).MinHeight(0)
}

func playerShownotes(c *ui.Context, s *State, ep api.Episode) {
	if len(ep.Shownotes) == 0 {
		emptyState(c, "没有单集简介", "这期节目还没有写 shownotes")
		return
	}
	layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
		markdown.Markdown(c, s.Shownotes(ep), markdown.MarkdownProps{})
	}).Grow(1).Basis(0).MinHeight(0)
}

// playCircle is the big accent transport button.
func playCircle(c *ui.Context, s *State, accent ui.Color) {
	b := ui.ButtonBase(c.Key("p-toggle")).Size(58, 58).Radius(29).Background(accent).
		Center().Cursor(ui.CursorPointer).Transition(popTransition).Label("播放或暂停").
		Shadow(0, 10, 26, -2, accent.Alpha(0.45))
	b.Children(func() {
		icon := lucide.Play()
		if s.player.IsPlaying() {
			icon = lucide.Pause()
		}
		ui.Icon(c, icon).FontSize(26).TextColor(ui.Hex("#141414"))
	})
	if b.Clicked() {
		s.player.Toggle()
	}
}

func livePill(c *ui.Context, text string, tint, fg ui.Color) {
	ui.Row(c).Height(24).PaddingX(10).Radius(12).AlignItems(ui.Center).
		Background(tint.Alpha(0.26)).Children(func() {
		display.Text(c, text, display.TextProps{}).FontSize(11).TextColor(fg)
	})
}

// podcastTint is the ambient colour of the episode: its podcast's own colour
// when the API gives one, Xiaoyuzhou yellow otherwise.
func podcastTint(ep api.Episode, fallback ui.Color) ui.Color {
	hex := ep.Podcast.Color.Light
	if hex == "" {
		hex = ep.Podcast.Color.Dark
	}
	if hex == "" || hex[0] != '#' {
		return fallback
	}
	return ui.Hex(hex)
}

// shownotesText turns the API's shownotes into readable markdown. The field is
// usually a JSON string of HTML ("<p>…</p>"), which used to be rendered with
// its tags and escapes visible.
func shownotesText(raw []byte) string {
	var text string
	switch {
	case len(raw) == 0:
		return ""
	case raw[0] == '"':
		if json.Unmarshal(raw, &text) != nil {
			text = string(raw)
		}
	case raw[0] == '{':
		var notes struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(raw, &notes)
		text = notes.Text
		if text == "" {
			text = string(raw)
		}
	default:
		text = string(raw)
	}
	return htmlToText(text)
}

// htmlToText keeps the structure the markdown renderer understands and drops
// the rest of the HTML, including escaped entities.
func htmlToText(s string) string {
	replacer := strings.NewReplacer(
		"\r\n", "\n",
		"<br>", "\n", "<br/>", "\n", "<br />", "\n",
		"</p>", "\n\n", "</div>", "\n", "</li>", "\n",
		"<li>", "- ", "<li >", "- ",
		"</h1>", "\n\n", "</h2>", "\n\n", "</h3>", "\n\n",
		"</blockquote>", "\n\n",
	)
	s = replacer.Replace(s)
	// Keep link text, drop the anchor.
	s = htmlAnchorRE.ReplaceAllString(s, "$1")
	s = htmlTagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	// Collapse the blank runs the tag removal leaves behind.
	s = blankRunRE.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func playlistDrawer(c *ui.Context, s *State) {
	feedback.Drawer(c, &s.playlistOpen, feedback.DrawerProps{
		Placement: feedback.Right, Size: 400, Title: "播放列表",
		Footer: func() {
			if action.Button(c, "清空", action.ButtonProps{}).Clicked() {
				s.player.ClearPlaylist()
			}
		},
	}, func() {
		queue := s.player.Queue()
		if len(queue) == 0 {
			emptyState(c, "播放列表是空的", "从节目页面添加单集")
			return
		}
		layout.ScrollArea(c, layout.ScrollAreaProps{}, func() {
			for i, item := range queue {
				playing := item.EID == s.player.Current().EID && s.player.IsPlaying()
				row := layout.Block(c.Key(i), layout.BlockProps{Clickable: true, Variant: layout.BlockOutlined}).Padding(8)
				row.Children(func() {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						cover(c, "cover", item.Cover, 48)
						ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
							display.Text(c, item.Title, display.TextProps{Rows: 1}).FontSize(13)
							if playing {
								label(c, "正在播放", true)
							} else {
								label(c, item.Podcast, true)
							}
						})
						if action.Button(c, "移除", action.ButtonProps{Size: theme.Small}).Clicked() {
							s.player.RemoveFromPlaylist(item.EID)
						}
					})
				})
				if row.Clicked() {
					selected := item
					s.goDo(func() {
						if err := s.player.Load(selected, 0); err == nil {
							s.player.Play()
						}
					})
				}
			}
		})
	})
}
