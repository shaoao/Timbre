package app

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/internal/api"
)

var playbackSpeeds = []float64{0.5, 0.8, 1, 1.1, 1.2, 1.3, 1.5, 1.7, 2, 3}

var (
	htmlAnchorRE = regexp.MustCompile(`(?s)<a [^>]*>(.*?)</a>`)
	htmlTagRE    = regexp.MustCompile(`<[^>]+>`)
	blankRunRE   = regexp.MustCompile(`\n{3,}`)
)

func playerBar(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	item := s.player.Current()
	if item.EID == "" {
		return
	}
	bar := ui.Row(c).Height(74).Shrink(0).Padding(8, 12).Gap(12).AlignItems(ui.Center).
		Background(tk.BgContainer).Border(1, tk.Border)
	bar.Children(func() {
		ui.Row(c).Width(270).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			// Clicking the track block opens the sheet, like the original
			// player bar does.
			info := ui.ButtonBase(c.Key("player-info")).Grow(1).Basis(0).MinWidth(0).Row().
				Gap(10).AlignItems(ui.Center).Justify(ui.Start).Radius(8).Cursor(ui.CursorPointer)
			info.Children(func() {
				cover(c, "player-cover", item.Cover, 48)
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
			ep := s.CurrentEpisode()
			iconButton(c, "fav", lucide.Heart(), "收藏", func() { s.ToggleFavorite(ep) }, ep.IsFavorited)
		})

		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				iconButton(c, "prev", lucide.SkipBack(), "上一集", func() { s.PlaySibling(-1) }, false)
				if s.player.IsLoading() {
					feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
				} else if s.player.IsPlaying() {
					iconButton(c, "toggle", lucide.Pause(), "暂停", s.player.Toggle, false)
				} else {
					iconButton(c, "toggle", lucide.Play(), "播放", s.player.Toggle, false)
				}
				iconButton(c, "next", lucide.SkipForward(), "下一集", func() { s.PlaySibling(1) }, false)
			})
			pos, duration := s.player.Position(), s.player.Duration()
			if duration <= 0 {
				duration = item.Duration
			}
			value := pos
			if choice.Slider(c, &value, choice.SliderProps{Min: 0, Max: max(duration, 1), Step: 1}).Changed() {
				s.player.Seek(value)
			}
			ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
				label(c, formatDuration(pos), true)
				label(c, formatDuration(duration), true)
			})
		})

		ui.Row(c).Width(300).Shrink(0).Gap(8).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			speedMenu(c, s)
			volumeControl(c, s)
			iconButton(c, "playlist", lucide.ListMusic(), "播放列表", s.TogglePlaylist, s.PlaylistOpen())
			iconButton(c, "expand", lucide.Maximize2(), "展开播放器", func() { s.SetPlayerExpanded(true) }, false)
		})
	})
}

func speedMenu(c *ui.Context, s *State) {
	rate := s.player.Rate()
	items := make([]overlay.MenuItem, 0, len(playbackSpeeds))
	for i, speed := range playbackSpeeds {
		items = append(items, overlay.MenuItem{Key: strconv.Itoa(i), Label: fmt.Sprintf("%.1fx", speed)})
	}
	chosen := overlay.DropdownMenu(c, &s.speedOpen, overlay.DropdownMenuProps{Items: items}, func(t ui.Element) {
		action.StyleButton(c, t, fmt.Sprintf("%.1fx", rate), action.ButtonProps{Size: theme.Small}).Children(func() {
			ui.Icon(c, lucide.ChevronDown()).FontSize(12)
		})
	})
	if chosen != "" {
		if i, err := strconv.Atoi(chosen); err == nil && i < len(playbackSpeeds) {
			s.SetSpeed(playbackSpeeds[i])
		}
	}
}

func volumeControl(c *ui.Context, s *State) {
	v := s.player.Volume() * 100
	if choice.Slider(c, &v, choice.SliderProps{Min: 0, Max: 100, Step: 5}).Changed() {
		s.player.SetVolume(v / 100)
	}
	if v < 5 {
		iconButton(c, "mute", lucide.VolumeX(), "取消静音", func() {
			s.player.SetVolume(s.volumeBefore)
		}, false)
	} else {
		iconButton(c, "volume", lucide.Volume2(), "静音", func() {
			s.volumeBefore = s.player.Volume()
			s.player.SetVolume(0)
		}, false)
	}
}

// playerFade slides the full-screen player up in a single soft motion.
var playerFade = ui.ElementTransition{
	Duration:     260 * time.Millisecond,
	Ease:         ui.CubicBezier(0.22, 0.8, 0.2, 1),
	ExitDuration: 180 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.4, 0, 1, 1),
	Enter:        &ui.Motion{Opacity: 0, YPercent: 4},
	Exit:         &ui.Motion{Opacity: 0, YPercent: 6},
}

// expandedPlayer is the full-screen listening room: a large cover, transport
// controls tinted with the podcast's own colour and Xiaoyuzhou's brand yellow,
// shownotes underneath, and the episode's comments beside it.
func expandedPlayer(c *ui.Context, s *State) {
	if !s.PlayerExpanded() {
		return
	}
	item := s.player.Current()
	if item.EID == "" {
		return
	}
	tk := theme.TokensOf(c)
	brand := tk.Yellow9
	// Follow the app theme: the comment cards and text widgets are theme
	// tokens, so forcing a dark room here would mix palettes.
	bg := ui.Hex("#0B0B0E")
	panel := ui.Hex("#16161B")
	line := ui.Hex("#2A2A31")
	title := ui.Hex("#F6F6F8")
	muted := ui.Hex("#9C9CA6")
	if !tk.Dark {
		bg = ui.Hex("#F7F4ED")
		panel = ui.Hex("#FFFFFF")
		line = ui.Hex("#EAE4D8")
		title = ui.Hex("#1A1A1E")
		muted = ui.Hex("#6E6A63")
	}
	tint := podcastTint(s.CurrentEpisode(), brand)

	ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(60).
		Background(bg).Transition(playerFade).Children(func() {
		// A blurred copy of the cover sits under everything, the way Apple
		// Music and Xiaoyuzhou build a room around each episode.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(-2).PassThrough().Children(func() {
			netimage.Image(c.Key("p-backdrop"), item.Cover).Fill().Blur(70).Opacity(0.22)
		})
		// Ambient wash: the podcast's colour fading into the page.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(560).ZIndex(-1).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: tint.Alpha(0.30), At: 0},
				{Color: bg.Alpha(0.9), At: 1},
			}})

		ui.Column(c).Fill().Padding(12, 28, 20, 28).Gap(10).Children(func() {
			// Top bar. Leave room for the macOS traffic lights.
			ui.Row(c).Height(40).Shrink(0).AlignItems(ui.Center).Gap(10).Padding(0, 0, 0, 76).Children(func() {
				roundIcon(c, "p-close", lucide.ChevronDown(), 18, title, func() { s.SetPlayerExpanded(false) })
				if live := s.LiveCount(); live != "" {
					livePill(c, live+" 人在听", tint, title)
				}
				ui.Box(c).Grow(1)
				label(c, "正在播放", true)
				ui.Box(c).Grow(1)
				roundIcon(c, "p-list", lucide.ListMusic(), 16, title, s.TogglePlaylist)
				roundIcon(c, "p-speed", lucide.Gauge(), 16, title, func() { s.speedOpen = !s.speedOpen })
			})

			ui.Row(c).Grow(1).Basis(0).MinHeight(0).Gap(28).AlignItems(ui.Stretch).Children(func() {
				// Left: cover, metadata and transport.
				ui.Column(c).Width(380).Shrink(0).MinHeight(0).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Shrink(0).Radius(18).Shadow(0, 24, 60, -6, ui.RGBA(0, 0, 0, 0.55)).Children(func() {
						cover(c, "big-cover", item.Cover, 264)
					})
					ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
						display.Text(c, item.Title, display.TextProps{Strong: true}).FontSize(21).TextAlign(ui.Center)
						display.Text(c, item.Podcast, display.TextProps{}).FontSize(13).TextColor(muted)
					})

					ui.Row(c).Gap(18).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						roundIcon(c, "e-prev", lucide.SkipBack(), 22, title, func() { s.PlaySibling(-1) })
						playCircle(c, s, brand)
						roundIcon(c, "e-next", lucide.SkipForward(), 22, title, func() { s.PlaySibling(1) })
						roundIcon(c, "e-clap", lucide.HeartHandshake(), 18, title, func() {
							at := max(s.player.Position(), 1)
							dur := max(s.player.Duration(), 1)
							s.goDo(func() {
								if err := s.client.EpisodeClap(item.EID, at, dur); err != nil {
									s.Say("标记失败：" + err.Error())
								} else {
									s.Say("已标记精彩时刻")
								}
							})
						})
						roundIcon(c, "e-detail", lucide.Info(), 18, title, func() { s.OpenEpisode(item.EID) })
					})

					pos := s.player.Position()
					duration := max(s.player.Duration(), 1)
					if choice.Slider(c, &pos, choice.SliderProps{Min: 0, Max: duration, Step: 1}).Changed() {
						s.player.Seek(pos)
					}
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						label(c, formatDuration(s.player.Position()), true)
						label(c, formatDuration(duration), true)
					})

					if ep := s.CurrentEpisode(); ep.EID != "" && len(ep.Shownotes) > 0 {
						ui.Column(c).FillWidth().Grow(1).Basis(0).MinHeight(0).Gap(6).Padding(12).
							Radius(12).Background(panel).Border(1, line).Children(func() {
							label(c, "单集简介", true)
							layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
								markdown.Markdown(c, s.Shownotes(ep), markdown.MarkdownProps{})
							}).Grow(1).Basis(0)
						})
					}
				})

				// Right: comments.
				ui.Column(c).Grow(1).Basis(0).MinHeight(0).Gap(10).Padding(16).
					Radius(16).Background(panel).Border(1, line).Children(func() {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						display.Text(c, "评论", display.TextProps{Strong: true}).FontSize(17).TextColor(title)
						before := s.commentSort
						action.Segmented(c, &s.commentSort, []string{"最热", "最新"}, action.SegmentedProps{})
						if s.commentSort != before {
							s.LoadComments(item.EID)
						}
						if live := s.LiveCount(); live != "" {
							livePill(c, live+" 人在听", tint, title)
						}
						ui.Box(c).Grow(1)
						iconButton(c, "c-refresh", lucide.RefreshCw(), "刷新", func() {
							s.LoadComments(item.EID)
							s.LoadLiveCount(item.EID)
						}, false)
					})
					ui.Row(c).Gap(8).Children(func() {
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
						comments := s.Comments()
						if len(comments) == 0 {
							emptyState(c, "还没有评论", "来说点什么吧")
						}
						for i, cm := range comments {
							commentCard(c, s, fmt.Sprintf("cm-%s-%d", cm.ID, i), cm)
						}
						if len(comments) > 0 {
							ui.Row(c).FillWidth().Justify(ui.Center).Padding(10, 0).Children(func() {
								label(c, "— 已经到底了 —", true)
							})
						}
					}).Grow(1).Basis(0)
				})
			})
		})
	})
}

// playCircle is the big brand-yellow transport button.
func playCircle(c *ui.Context, s *State, brand ui.Color) {
	b := ui.ButtonBase(c.Key("p-toggle")).Size(58, 58).Radius(29).Background(brand).
		Center().Cursor(ui.CursorPointer).Shadow(0, 8, 22, 0, ui.RGBA(0, 0, 0, 0.28))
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

func roundIcon(c *ui.Context, key any, icon *ui.SVG, size float32, color ui.Color, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Size(size+22, size+22).Radius((size + 22) / 2).
		Center().Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Icon(c, icon).FontSize(size).TextColor(color)
	})
	if b.Clicked() {
		onClick()
	}
}

func livePill(c *ui.Context, text string, tint, fg ui.Color) {
	ui.Row(c).Height(26).PaddingX(10).Radius(13).AlignItems(ui.Center).
		Background(tint.Alpha(0.28)).Children(func() {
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
