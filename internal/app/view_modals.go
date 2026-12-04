package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/markdown"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
	"github.com/shaoao/timbre/internal/api"
)

func modalHost(c *ui.Context, s *State) {
	kind, uid, pid, eid, data := s.Modal()
	open := true
	switch kind {
	case ModalConfirm:
		title, body, yes := s.Confirm()
		if feedback.Modal(c, &open, feedback.ModalProps{Title: title, OkText: "确定", CancelText: "取消"}, func() {
			ui.Text(c, body).LineHeight(1.6)
		}) {
			if yes != nil {
				yes()
			}
			s.CloseModal()
		}
	case ModalEpisode:
		var ep api.Episode
		_ = json.Unmarshal(data, &ep)
		if feedback.Modal(c, &open, feedback.ModalProps{Title: ep.Title, Width: 900, NoFooter: true}, func() {
			tk := theme.TokensOf(c)
			ui.Column(c).Gap(18).Children(func() {
				ui.Row(c).Gap(20).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Shrink(0).Radius(14).Shadow(0, 18, 44, -10, ui.RGBA(0, 0, 0, 0.4)).Children(func() {
						cover(c, "detail-cover", episodeCoverURL(ep), 168)
					})
					ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(9).Children(func() {
						display.Text(c, ep.Podcast.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(13)
						ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
							label(c, formatDuration(float64(ep.Duration)), true)
							if ep.PlayCount > 0 {
								ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, lucide.Play()).FontSize(12).TextColor(tk.TextTertiary)
									label(c, formatFullCount(ep.PlayCount), true)
								})
							}
							if ep.CommentCount > 0 {
								ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, lucide.MessageCircle()).FontSize(12).TextColor(tk.TextTertiary)
									label(c, formatFullCount(ep.CommentCount), true)
								})
							}
						})
						ui.Row(c).Gap(8).Padding(6, 0, 0, 0).Children(func() {
							if action.Button(c, "播放", action.ButtonProps{Variant: action.Primary}).Clicked() {
								s.PlayEpisode(ep, true, 0)
								s.CloseModal()
							}
							if action.Button(c, "加入列表", action.ButtonProps{}).Clicked() {
								s.AddToPlaylist(ep)
							}
							fav := "收藏"
							if ep.IsFavorited {
								fav = "已收藏"
							}
							if action.Button(c, fav, action.ButtonProps{}).Clicked() {
								s.ToggleFavorite(ep)
							}
						})
					})
				})
				if len(ep.Shownotes) > 0 {
					ui.Row(c).FillWidth().Height(1).Background(tk.Border)
					layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
						shownotesRich(c, s, s.Shownotes(ep), episodeAccent(ep, tk.Yellow9))
					}).Height(360)
				}
			})
		}) {
			s.CloseModal()
		}
	case ModalProfile:
		feedback.Drawer(c, &open, feedback.DrawerProps{Placement: feedback.Right, Size: 480, Title: "用户主页"}, func() {
			userProfileContent(c, s, uid)
		})
	case ModalPodcast:
		feedback.Drawer(c, &open, feedback.DrawerProps{Placement: feedback.Right, Size: 520, Title: "节目详情"}, func() {
			pod, eps, _, _ := s.PodcastView()
			if pod.PID != pid {
				// The drawer may open for a podcast other than the page
				// behind it; load both its detail and its own episodes.
				pod, _ = s.client.PodcastDetail(pid)
				eps = nil
				if list, err := s.client.EpisodeList(pid, "desc", nil); err == nil {
					_ = json.Unmarshal(list.Data, &eps)
				}
			}
			podcastContent(c, s, pod, eps)
		})
	case ModalSticker:
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "贴纸库", Width: 812, NoFooter: true}, func() {
			stickers := s.Stickers()
			if len(stickers) == 0 {
				emptyState(c, "还没有贴纸", "多听节目就有机会获得")
				return
			}
			sel := s.SelectedSticker()
			if sel >= len(stickers) {
				sel = -1
			}
			ui.Row(c).Gap(18).Height(420).AlignItems(ui.Stretch).Children(func() {
				ui.Column(c).Width(470).Shrink(0).Children(func() {
					layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
						layout.Grid(c, layout.GridProps{MaxItemWidth: 142, MaxColumns: 3, Gap: 8}).Children(func() {
							for i, sticker := range stickers {
								stickerTile(c, s, i, sticker, i == sel)
							}
						})
					}).Height(420)
				})
				stickerDetail(c, s, stickers, sel)
			})
		}) {
			s.CloseModal()
		}
	case ModalComment:
		feedback.Drawer(c, &open, feedback.DrawerProps{Placement: feedback.Right, Size: 520, Title: "评论"}, func() {
			if eid != "" && s.commentEID != eid {
				s.LoadComments(eid)
			}
			layout.ScrollArea(c, layout.ScrollAreaProps{}, func() {
				comments, _, more, loading := s.CommentsPage()
				for i, cm := range comments {
					commentCard(c, s, fmt.Sprintf("mc-%s-%d", cm.ID, i), cm)
				}
				end := ui.Box(c).FillWidth().Height(1)
				if more && !loading && end.Bounds().Y > 0 && end.Bounds().Y < s.viewBottom+260 {
					s.LoadMoreComments()
				}
				if loading && len(comments) > 0 {
					feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
				}
			})
		})
	case ModalMileage:
		m := s.Mileage()
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "收听里程", Width: 520}, func() {
			ui.Column(c).Gap(10).Children(func() {
				label(c, m.Tagline, true)
				stat(c, "总时长", formatDuration(float64(m.TotalPlayedSeconds)))
				stat(c, "最近 7 天", formatDuration(float64(m.LastSevenDayPlayedSeconds)))
				stat(c, "最近 30 天", formatDuration(float64(m.LastThirtyDayPlayedSeconds)))
			})
		}) {
			s.CloseModal()
		}
	case ModalBulletin:
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "节目公告", Width: 720, NoFooter: true}, func() {
			layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
				markdown.Markdown(c, bulletinText(data), markdown.MarkdownProps{})
			}).Height(460)
		}) {
			s.CloseModal()
		}
	case ModalChangelog:
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "更新内容", Width: 720, NoFooter: true}, func() {
			layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
				markdown.Markdown(c, s.Changelog(), markdown.MarkdownProps{})
			}).Height(460)
		}) {
			s.CloseModal()
		}
	case ModalUpgrade:
		info := s.UpgradeInfo()
		latest := ""
		if info != nil && info.Latest != nil {
			latest = info.Latest.TagName
		}
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "检查更新", Width: 520, NoFooter: true}, func() {
			ui.Column(c).Gap(12).Children(func() {
				label(c, "当前版本 v"+bridge.APP_VERSION, true)
				label(c, "最新版本 "+latest, true)
				if p := s.Progress(); p > 0 {
					feedback.Progress(c, p*100, feedback.ProgressProps{ShowInfo: true, Label: "下载更新包"})
				}
				ui.Row(c).Gap(8).Children(func() {
					if action.Button(c, "下载", action.ButtonProps{Variant: action.Primary}).Clicked() {
						s.DownloadUpgrade()
					}
					if action.Button(c, "安装", action.ButtonProps{}).Clicked() {
						s.InstallUpgrade()
					}
					if action.Button(c, "查看更新内容", action.ButtonProps{Variant: action.Text}).Clicked() {
						s.OpenChangelog()
					}
				})
			})
		}) {
			s.CloseModal()
		}
	case ModalProxy:
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "HTTP 代理", Width: 480, OkText: "保存"}, func() {
			ui.Column(c).Gap(12).Children(func() {
				// Bind the persistent fields: a per-frame local would reset the
				// switch and the text inputs as soon as they changed.
				choice.Switch(c, &s.proxyEnabled, choice.SwitchProps{}).Label("启用代理")
				field.Input(c, &s.proxyIP, field.InputProps{Placeholder: "IP 地址，如 127.0.0.1"})
				field.Input(c, &s.proxyPort, field.InputProps{Placeholder: "端口，如 7890"})
				if action.Button(c, "测试连接", action.ButtonProps{}).Clicked() {
					s.SetProxy(s.proxyEnabled, s.proxyIP, s.proxyPort)
					s.TestProxy()
				}
			})
		}) {
			s.SetProxy(s.proxyEnabled, s.proxyIP, s.proxyPort)
			s.CloseModal()
		}
	case ModalBlocked:
		feedback.Drawer(c, &open, feedback.DrawerProps{Placement: feedback.Right, Size: 460, Title: "小黑屋"}, func() {
			users := s.Blocked()
			if len(users) == 0 {
				emptyState(c, "小黑屋是空的", "")
				return
			}
			layout.ScrollArea(c, layout.ScrollAreaProps{}, func() {
				for i, user := range users {
					userRow(c, s, fmt.Sprintf("block-%s-%d", user.UID, i), user, "")
					if action.Button(c, "移出小黑屋", action.ButtonProps{Size: theme.Small}).Clicked() {
						uid := user.UID
						s.goDo(func() {
							if err := s.client.BlockedRemove(uid); err != nil {
								s.Say("操作失败：" + err.Error())
							}
							s.LoadSettings()
						})
					}
				}
			})
		})
	case ModalFollow:
		title := "关注"
		if s.FollowKind() == "follower" {
			title = "粉丝"
		}
		if feedback.Modal(c, &open, feedback.ModalProps{Title: title, Width: 520, NoFooter: true}, func() {
			users := s.Followers()
			if len(users) == 0 {
				emptyState(c, "这里还空着", "多分享你的播客，就会有人出现")
				return
			}
			label(c, fmt.Sprintf("共 %d 人", len(users)), true)
			layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
				ui.Column(c).Gap(2).Children(func() {
					for i, user := range users {
						userRow(c, s, fmt.Sprintf("follow-%s-%d", user.UID, i), user, "")
					}
				})
			}).Height(440)
		}) {
			s.CloseModal()
		}
	case ModalSubs:
		if feedback.Modal(c, &open, feedback.ModalProps{Title: "订阅的节目", Width: 720, NoFooter: true}, func() {
			pods := s.ProfileSubscriptions()
			if len(pods) == 0 {
				emptyState(c, "还没有订阅", "TA 可能刚来小宇宙")
				return
			}
			label(c, fmt.Sprintf("共 %d 个节目", len(pods)), true)
			layout.ScrollArea(c, layout.ScrollAreaProps{Fade: true}, func() {
				layout.Grid(c, layout.GridProps{MaxItemWidth: 150, MaxColumns: 4, Gap: 16}).Children(func() {
					for i, pod := range pods {
						podcastTile(c, s, fmt.Sprintf("psub-%s-%d", pod.PID, i), pod)
					}
				})
			}).Height(440)
		}) {
			s.CloseModal()
		}
	}
	if !open && kind != ModalNone {
		s.CloseModal()
	}
}

// stickerTile is one collectible card inside the sticker-library modal. It
// lifts under the pointer and pops when chosen.
func stickerTile(c *ui.Context, s *State, i int, sticker api.Sticker, selected bool) {
	tk := theme.TokensOf(c)
	card := ui.ButtonBase(c.Key(fmt.Sprintf("sticker-%d", i))).Width(142).Padding(7).
		Column().Gap(6).AlignItems(ui.Center).Radius(14).Cursor(ui.CursorPointer).
		Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Colors: true, Shadows: true})
	hover := card.AnimateTo("hover", boolFloat(card.Hovered()), ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	press := card.AnimateTo("press", boolFloat(card.Pressed()), ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut})
	lift := 1 + 0.045*hover - 0.05*press
	if selected {
		lift += 0.03
	}
	card.Scale(lift, lift)
	switch {
	case selected:
		card.Background(tk.Yellow.Alpha(0.16)).Border(1, tk.Yellow.Alpha(0.5))
		tk.Elevate(card, theme.BoxShadowSecondary)
	case card.Hovered():
		card.Background(tk.FillSecondary)
	}
	card.Children(func() {
		cover(c, "sticker-img", sticker.Image.PicURL, 108)
		display.Text(c, sticker.Name, display.TextProps{Rows: 1, Strong: selected}).FontSize(13)
		label(c, sticker.Issuer, true)
	})
	if card.Clicked() {
		s.SelectSticker(i)
	}
}

// stickerDetail shows the chosen sticker large, with its issue data. It fades
// and slides in whenever the selection changes.
func stickerDetail(c *ui.Context, s *State, stickers []api.Sticker, sel int) {
	tk := theme.TokensOf(c)
	pane := ui.Column(c).Grow(1).Basis(0).MinWidth(0).Padding(20).Radius(20).Gap(9).
		Background(tk.FillQuaternary).Border(1, tk.Border).AlignItems(ui.Center).Justify(ui.Center)
	if sel < 0 || sel >= len(stickers) {
		pane.Children(func() {
			ui.Icon(c, lucide.Sparkles()).FontSize(34).TextColor(tk.Yellow)
			display.Text(c, "点选一张贴纸", display.TextProps{Strong: true}).FontSize(15)
			label(c, "查看发行方、收藏日期与限量编号", true)
		})
		return
	}
	st := stickers[sel]
	pane.Key(fmt.Sprintf("sticker-detail-%d", sel)).Transition(pageFade)
	pane.Children(func() {
		ui.Box(c).Shrink(0).Padding(16).Radius(999).Background(tk.Yellow.Alpha(0.12)).
			Border(1, tk.Yellow.Alpha(0.24)).Children(func() {
			cover(c, "sticker-big", st.Image.PicURL, 168)
		})
		display.Text(c, st.Name, display.TextProps{Strong: true}).FontSize(18)
		if st.Description != "" {
			display.Text(c, st.Description, display.TextProps{Rows: 2, Type: display.TextSecondary}).
				FontSize(12).LineHeight(1.5)
		}
		ui.Row(c).Gap(6).Wrap().Justify(ui.Center).Children(func() {
			stickerMeta(c, "获得", stickerDate(st.OwnedAt))
			if st.Issuer != "" {
				stickerMeta(c, "发行", st.Issuer)
			}
			if st.Number != "" {
				stickerMeta(c, "编号", "No."+st.Number)
			}
		})
		ui.Row(c).Gap(10).Padding(6, 0, 0, 0).Children(func() {
			nav := func(icon *ui.SVG, labelText string, delta int) {
				b := ui.ButtonBase(c.Key("sticker-"+labelText)).Size(30, 30).Radius(15).
					Center().Cursor(ui.CursorPointer).Background(tk.BgContainer).Border(1, tk.Border).
					Transition(popTransition)
				if b.Hovered() {
					b.Background(tk.FillSecondary)
				}
				b.Children(func() { ui.Icon(c, icon).FontSize(14).TextColor(tk.TextSecondary) })
				if b.Clicked() {
					next := (sel + delta + len(stickers)) % len(stickers)
					s.SelectSticker(next)
				}
			}
			nav(lucide.ChevronLeft(), "上一张", -1)
			label(c, fmt.Sprintf("%d / %d", sel+1, len(stickers)), true)
			nav(lucide.ChevronRight(), "下一张", 1)
		})
	})
}

func stickerMeta(c *ui.Context, key, value string) {
	tk := theme.TokensOf(c)
	ui.Row(c).Gap(4).Padding(4, 9).Radius(999).Background(tk.BgContainer).
		Border(1, tk.Border).Children(func() {
		display.Text(c, key, display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
		display.Text(c, value, display.TextProps{Strong: true}).FontSize(11)
	})
}

func stickerDate(iso string) string {
	if iso == "" {
		return "未知"
	}
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05Z", iso)
	}
	if err != nil {
		if len(iso) >= 10 {
			return iso[:10]
		}
		return iso
	}
	return t.Format("2006年1月2日")
}

func stat(c *ui.Context, labelText, value string) {
	ui.Row(c).Padding(10, 12).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, labelText).Grow(1).FontSize(14)
		display.Text(c, value, display.TextProps{Strong: true}).FontSize(18)
	})
}

func userProfileContent(c *ui.Context, s *State, uid string) {
	user, stats, played, _, _, _ := s.ProfileView()
	if user.UID == "" || user.UID != uid {
		feedback.Spin(c, feedback.SpinProps{}, nil)
		return
	}
	ui.Column(c).Padding(16).Gap(14).Children(func() {
		ui.Row(c).Gap(16).Children(func() {
			if user.Avatar.Picture.PicURL != "" {
				roundCover(c, "profile-avatar", user.Avatar.Picture.PicURL, 80)
			}
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				display.Text(c, user.Nickname, display.TextProps{Strong: true}).FontSize(21)
				if user.Bio != "" {
					display.Text(c, user.Bio, display.TextProps{Type: display.TextSecondary}).LineHeight(1.5)
				}
				label(c, fmt.Sprintf("关注 %d · 粉丝 %d · 订阅 %d", stats.FollowingCount, stats.FollowerCount, stats.SubscriptionCount), true)
				if user.IPLoc != "" {
					label(c, "IP 属地 "+user.IPLoc, true)
				}
			})
		})
		follow := "关注"
		if user.Relation == "FOLLOWING" {
			follow = "已关注"
		}
		if action.Button(c, follow, action.ButtonProps{Variant: action.Primary}).Clicked() {
			relation := "FOLLOWING"
			if follow == "已关注" {
				relation = "STRANGE"
			}
			s.goDo(func() { _ = s.client.RelationUpdate(uid, relation) })
			s.LoadProfile(uid)
		}
		if action.Button(c, "拉黑", action.ButtonProps{}).Clicked() {
			s.AskConfirm("拉黑用户", "确定要将该用户加入小黑屋吗？", func() {
				s.goDo(func() { _ = s.client.BlockedCreate(uid) })
			})
		}
		sectionHeader(c, "最近听过", "", nil)
		if len(played) == 0 {
			label(c, "暂无收听记录", true)
		}
		for i, ep := range played {
			episodeRow(c, s, fmt.Sprintf("mp-%s-%d", ep.EID, i), ep, true, true)
		}
	})
}

func podcastContent(c *ui.Context, s *State, pod api.Podcast, eps []api.Episode) {
	if pod.PID == "" {
		feedback.Spin(c, feedback.SpinProps{}, nil)
		return
	}
	ui.Column(c).Padding(16).Gap(12).Children(func() {
		ui.Row(c).Gap(14).Children(func() {
			cover(c, "modal-podcast", pod.Image.PicURL, 112)
			ui.Column(c).Grow(1).Gap(6).Children(func() {
				display.Text(c, pod.Title, display.TextProps{Strong: true}).FontSize(20)
				label(c, fmt.Sprintf("%d 期 · %s 订阅", pod.EpisodeCount, formatFullCount(pod.SubscriptionCount)), true)
				subText := "订阅"
				if strings.Contains(pod.SubscriptionStatus, "SUBSCRIBED") {
					subText = "已订阅"
				}
				if action.Button(c, subText, action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
					s.ToggleSubscribe(pod)
				}
			})
		})
		if pod.Description != "" {
			markdown.Markdown(c, htmlToText(pod.Description), markdown.MarkdownProps{})
		}
		sectionHeader(c, "最新单集", "", nil)
		for i, ep := range eps {
			episodeRow(c, s, fmt.Sprintf("me-%s-%d", ep.EID, i), ep, false, true)
		}
	})
}

var _ = lucide.Info
