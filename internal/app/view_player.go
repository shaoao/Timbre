package app

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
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
)

var playbackSpeeds = []float64{0.5, 0.8, 1, 1.1, 1.2, 1.3, 1.5, 1.7, 2, 3}

func playerBar(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	item := s.player.Current()
	if item.EID == "" {
		return
	}
	bar := ui.Row(c).Height(74).Shrink(0).Padding(8, 12).Gap(12).AlignItems(ui.Center).
		Background(tk.BgContainer).Border(1, tk.Border)
	bar.Children(func() {
		ui.Row(c).Width(240).Shrink(0).Gap(10).AlignItems(ui.Center).Children(func() {
			cover(c, "player-cover", item.Cover, 48)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
				display.Text(c, item.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(13)
				label(c, item.Podcast, true)
			})
			ep := s.CurrentEpisode()
			iconButton(c, "fav", lucide.Heart(), "收藏", func() { s.ToggleFavorite(ep) }, ep.IsFavorited)
		})

		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				iconButton(c, "back15", lucide.Rewind(), "后退 15 秒", func() { s.player.Skip(-15) }, false)
				if s.player.IsLoading() {
					feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
				} else if s.player.IsPlaying() {
					iconButton(c, "toggle", lucide.Pause(), "暂停", s.player.Toggle, false)
				} else {
					iconButton(c, "toggle", lucide.Play(), "播放", s.player.Toggle, false)
				}
				iconButton(c, "forward15", lucide.FastForward(), "前进 15 秒", func() { s.player.Skip(15) }, false)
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
	if err := s.player.Err(); err != "" {
		label(c, err, true)
	}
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

func expandedPlayer(c *ui.Context, s *State) {
	feedback.Drawer(c, &s.playerExpanded, feedback.DrawerProps{
		Placement: feedback.Bottom, Size: 620,
	}, func() {
		item := s.player.Current()
		if item.EID == "" {
			return
		}
		ui.Row(c).Gap(24).Padding(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(360).Shrink(0).Gap(14).Children(func() {
				cover(c, "big-cover", item.Cover, 260)
				display.Text(c, item.Title, display.TextProps{Strong: true}).FontSize(20)
				label(c, item.Podcast, true)
				ui.Row(c).Gap(10).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					iconButton(c, "e-back", lucide.Rewind(), "后退 15 秒", func() { s.player.Skip(-15) }, false)
					if s.player.IsPlaying() {
						iconButton(c, "e-toggle", lucide.Pause(), "暂停", s.player.Toggle, false)
					} else {
						iconButton(c, "e-toggle", lucide.Play(), "播放", s.player.Toggle, false)
					}
					iconButton(c, "e-forward", lucide.FastForward(), "前进 15 秒", func() { s.player.Skip(15) }, false)
					iconButton(c, "clap", lucide.ThumbsUp(), "标记精彩时刻", func() {
						s.goDo(func() {
							if err := s.client.EpisodeClap(item.EID, s.player.Position(), s.player.Duration()); err != nil {
								s.Say("标记失败：" + err.Error())
							} else {
								s.Say("已标记精彩时刻")
							}
						})
					}, false)
					iconButton(c, "detail", lucide.Info(), "单集详情", func() { s.OpenEpisode(item.EID) }, false)
				})
				pos := s.player.Position()
				duration := max(s.player.Duration(), 1)
				if choice.Slider(c, &pos, choice.SliderProps{Min: 0, Max: duration, Step: 1}).Changed() {
					s.player.Seek(pos)
				}
				label(c, formatDuration(s.player.Position())+" / "+formatDuration(duration), true)
				if ep := s.CurrentEpisode(); ep.EID != "" && len(ep.Shownotes) > 0 {
					layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
						markdown.Markdown(c, shownotesText(ep.Shownotes), markdown.MarkdownProps{})
					}).Height(110)
				}
			})
			ui.Column(c).Grow(1).Basis(0).MinHeight(0).Gap(8).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					display.Text(c, "评论", display.TextProps{Strong: true}).FontSize(17)
					action.Segmented(c, &s.commentSort, []string{"最热", "最新"}, action.SegmentedProps{})
					if action.Button(c, "刷新", action.ButtonProps{Size: theme.Small}).Clicked() {
						s.LoadComments(item.EID)
						s.LoadLiveCount(item.EID)
					}
					if live := s.LiveCount(); live != "" {
						label(c, live+" 人在听", true)
					}
				})
				ui.Row(c).Gap(8).Children(func() {
					placeholder := "写下你的评论…"
					if s.ReplyTo() != "" {
						placeholder = "回复评论…"
					}
					field.Input(c, &s.modalText, field.InputProps{Placeholder: placeholder})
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
				}).Grow(1).Basis(0)
			})
		})
	})
}

func shownotesText(raw []byte) string {
	var notes struct {
		Text string `json:"text"`
	}
	if len(raw) > 0 && raw[0] == '{' {
		_ = json.Unmarshal(raw, &notes)
		if notes.Text != "" {
			return notes.Text
		}
	}
	return string(raw)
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
				row := layout.Block(c.Key(i), layout.BlockProps{Clickable: true, Variant: layout.BlockOutlined}).Padding(8).Gap(10)
				row.Children(func() {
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
