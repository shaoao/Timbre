package app

import (
	"encoding/json"
	"fmt"
	"sort"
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
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/bridge"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/player"
)

func homePage(c *ui.Context, s *State) {
	home := s.Home()
	if home.Loading && len(home.Popular) == 0 {
		feedback.Spin(c, feedback.SpinProps{Size: theme.Large}, nil)
		return
	}

	greetingHero(c, s)

	if len(home.EditorPicks) > 0 {
		featuredEpisode(c, s, home.EditorPicks[0])
	}

	// Continue where the listener left off: the subscription list is already
	// in memory, so this section costs no extra request.
	subs := s.Subscriptions()
	if len(subs) > 0 {
		updates := append([]api.Podcast(nil), subs...)
		sort.SliceStable(updates, func(i, j int) bool {
			return updates[i].LatestEpisodePubDate > updates[j].LatestEpisodePubDate
		})
		if len(updates) > 12 {
			updates = updates[:12]
		}
		sectionHeader(c, "订阅更新", "查看全部", func() { s.Navigate(RouteSubscription, "", "") })
		ui.ScrollHorizontal(c).Height(200).Children(func() {
			ui.Row(c).Gap(14).Children(func() {
				for i, pod := range updates {
					podcastCard(c, s, fmt.Sprintf("upd-%s-%d", pod.PID, i), pod, 124)
				}
			})
		})
	}

	if played := s.Played(); len(played) > 0 {
		sectionHeader(c, "继续收听", "全部", func() { s.Navigate(RouteProfile, "", s.CurrentUser().UID) })
		ui.ScrollHorizontal(c).Height(100).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range played {
					episodeCard(c, s, fmt.Sprintf("cont-%s-%d", ep.EID, i), ep, 320)
				}
			})
		})
	}

	if len(home.Popular) > 0 {
		sectionHeader(c, "大家都在听", "换一换", s.RefreshPopular)
		ui.ScrollHorizontal(c).Height(100).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.Popular {
					episodeCard(c, s, fmt.Sprintf("popular-%s-%d", ep.EID, i), ep, 340)
				}
			})
		})
	}
	if len(home.EditorPicks) > 0 {
		sectionHeader(c, "编辑精选", "", nil)
		ui.ScrollHorizontal(c).Height(100).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.EditorPicks {
					episodeCard(c, s, fmt.Sprintf("editor-%s-%d", ep.EID, i), ep, 340)
				}
			})
		})
	}
	if len(home.Recommended) > 0 {
		sectionHeader(c, "精选节目", "", nil)
		ui.ScrollHorizontal(c).Height(188).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				for i, pod := range home.Recommended {
					podcastCard(c, s, fmt.Sprintf("rec-%s-%d", pod.PID, i), pod, 112)
				}
			})
		})
	}
	if len(home.Likes) > 0 {
		sectionHeader(c, "TA 们的喜欢", "", nil)
		ui.ScrollHorizontal(c).Height(100).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, pick := range home.Likes {
					ep := pick.Episode
					episodeCard(c, s, fmt.Sprintf("like-%s-%d", ep.EID, i), ep, 340)
				}
			})
		})
	}
	if len(home.NewPodcasts) > 0 {
		sectionHeader(c, "TA 们开始创作新播客", "", nil)
		ui.ScrollHorizontal(c).Height(100).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.NewPodcasts {
					episodeCard(c, s, fmt.Sprintf("new-%s-%d", ep.EID, i), ep, 340)
				}
			})
		})
	}
}

// greetingHero is the soft identity banner at the top of the discover page.
func greetingHero(c *ui.Context, s *State) {
	tk := theme.TokensOf(c)
	user := s.CurrentUser()
	hour := time.Now().Hour()
	greet := "晚上好"
	switch {
	case hour < 6:
		greet = "夜深了"
	case hour < 11:
		greet = "早上好"
	case hour < 14:
		greet = "中午好"
	case hour < 18:
		greet = "下午好"
	}
	name := user.Nickname
	if name == "" {
		name = "朋友"
	}
	ui.Row(c).FillWidth().Padding(20, 22).Radius(20).Gap(16).AlignItems(ui.Center).
		Background(tk.Yellow.Alpha(0.16)).Border(1, tk.Yellow.Alpha(0.28)).Children(func() {
		if user.Avatar.Picture.PicURL != "" {
			roundCover(c, "home-avatar", user.Avatar.Picture.PicURL, 48)
		}
		ui.Column(c).Grow(1).Basis(0).Gap(3).Children(func() {
			display.Text(c, fmt.Sprintf("%s，%s", greet, name), display.TextProps{Strong: true}).FontSize(20)
			hint := "今天想听点什么？在顶部搜索，或从下面的推荐开始。"
			if subs := len(s.Subscriptions()); subs > 0 {
				hint = fmt.Sprintf("你有 %d 个订阅，下面整理了最新的更新和继续收听。", subs)
			}
			label(c, hint, true)
		})
		ui.Row(c).Shrink(0).Gap(8).Children(func() {
			if played := s.Played(); len(played) > 0 {
				if action.Button(c, "继续收听", action.ButtonProps{Variant: action.Primary}).Clicked() {
					s.PlayEpisode(played[0], true, 0)
				}
			}
			if eps := s.Home().Popular; len(eps) > 0 {
				if action.Button(c, "随便听听", action.ButtonProps{}).Clicked() {
					pick := eps[int(time.Now().UnixNano())%len(eps)]
					s.PlayEpisode(pick, true, 0)
				}
			}
		})
	})
}

// featuredEpisode is the large "today's pick" card that gives the home page
// a focal point instead of another identical shelf.
func featuredEpisode(c *ui.Context, s *State, ep api.Episode) {
	tk := theme.TokensOf(c)
	accent := episodeAccent(ep, tk.Yellow9)
	card := ui.Row(c).FillWidth().Padding(18).Radius(18).Gap(18).AlignItems(ui.Center).
		Background(tk.FillQuaternary).Border(1, tk.Border)
	card.Children(func() {
		ui.Box(c).Shrink(0).Radius(12).Shadow(0, 14, 34, -8, ui.RGBA(0, 0, 0, 0.28)).Children(func() {
			cover(c, "featured-cover", episodeCoverURL(ep), 132)
		})
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				display.Tag(c, "今日精选", display.TagProps{Size: theme.Small})
				label(c, ep.Podcast.Title, true)
				if meta := episodeMeta(ep); meta != "" {
					label(c, meta, true)
				}
			})
			display.Text(c, ep.Title, display.TextProps{Rows: 2, Strong: true}).FontSize(19).LineHeight(1.3)
			if desc := htmlToText(ep.Description); desc != "" {
				display.Text(c, desc, display.TextProps{Rows: 2, Type: display.TextSecondary}).FontSize(12).LineHeight(1.6)
			}
		})
		ui.Column(c).Shrink(0).Gap(8).AlignItems(ui.End).Children(func() {
			b := ui.ButtonBase(c.Key("featured-play")).Height(34).PaddingX(18).Radius(17).
				Row().Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer).
				Background(accent).Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Colors: true})
			b.Children(func() {
				ui.Icon(c, lucide.Play()).FontSize(14).TextColor(ui.Hex("#141414"))
				display.Text(c, "立即收听", display.TextProps{Strong: true}).FontSize(12).TextColor(ui.Hex("#141414"))
			})
			if b.Clicked() {
				s.PlayEpisode(ep, true, 0)
			}
			if action.Button(c, "收藏", action.ButtonProps{Size: theme.Small}).Clicked() {
				s.ToggleFavorite(ep)
			}
		})
	})
}

func searchPage(c *ui.Context, s *State) {
	data, keyword, tab := s.SearchView()
	if keyword == "" {
		emptyState(c, "搜索小宇宙", "在上方搜索框输入节目、单集或用户")
		return
	}
	pageHeading(c, "搜索结果", fmt.Sprintf("“%s” 的相关内容", keyword))
	if data.Loading {
		ui.Column(c).FillWidth().Padding(60, 0).AlignItems(ui.Center).Gap(12).Children(func() {
			feedback.Spin(c, feedback.SpinProps{Size: theme.Large}, nil)
			label(c, "正在为你搜索…", true)
		})
		return
	}
	items := []nav.TabItem{
		{Label: fmt.Sprintf("节目 %d", len(data.Podcasts))},
		{Label: fmt.Sprintf("单集 %d", len(data.Episodes))},
		{Label: fmt.Sprintf("用户 %d", len(data.Users))},
	}
	nav.Tabs(c, &s.searchTab, nav.TabsProps{Items: items}, func(i int) {
		ui.Column(c).Key(fmt.Sprintf("search-tab-%d", i)).FillWidth().Gap(10).Transition(pageFade).Children(func() {
			switch i {
			case 0:
				if len(data.Podcasts) == 0 {
					emptyState(c, "没有找到节目", "换个关键词试试")
				}
				layout.Grid(c, layout.GridProps{MaxItemWidth: 150, MaxColumns: 8}).Children(func() {
					for i, pod := range data.Podcasts {
						podcastCard(c, s, fmt.Sprintf("sp-%s-%d", pod.PID, i), pod, 104)
					}
				})
			case 1:
				if len(data.Episodes) == 0 {
					emptyState(c, "没有找到单集", "换个关键词试试")
				}
				for i, ep := range data.Episodes {
					episodeRow(c, s, fmt.Sprintf("se-%s-%d", ep.EID, i), ep, true, true)
				}
			case 2:
				if len(data.Users) == 0 {
					emptyState(c, "没有找到用户", "换个关键词试试")
				}
				for i, user := range data.Users {
					userRow(c, s, fmt.Sprintf("su-%s-%d", user.UID, i), user, user.Relation)
				}
			}
		})
	})
	_ = tab
}

func subscriptionPage(c *ui.Context, s *State) {
	podcasts := s.Subscriptions()
	pageHeading(c, "我的订阅", fmt.Sprintf("共 %d 个节目", len(podcasts)))
	if len(podcasts) == 0 {
		emptyState(c, "还没有订阅", "在发现页找到喜欢的节目吧")
		return
	}
	layout.Grid(c, layout.GridProps{MaxItemWidth: 180, MaxColumns: 6}).Children(func() {
		for i, pod := range podcasts {
			podcastCard(c, s, fmt.Sprintf("sub-%s-%d", pod.PID, i), pod, 116)
		}
	})
}

func favoritesPage(c *ui.Context, s *State) {
	eps, comments, tab := s.Favorites()
	pageHeading(c, "我的收藏", "收藏的单集和评论")
	nav.Tabs(c, &s.favTab, nav.TabsProps{Items: []nav.TabItem{
		{Label: fmt.Sprintf("单集 %d", len(eps))},
		{Label: fmt.Sprintf("评论 %d", len(comments))},
	}}, func(i int) {
		ui.Column(c).Key(fmt.Sprintf("fav-tab-%d", i)).FillWidth().Gap(10).Transition(pageFade).Children(func() {
			if i == 0 {
				if len(eps) == 0 {
					emptyState(c, "没有收藏的单集", "在播放页点击爱心即可收藏")
					return
				}
				for i, ep := range eps {
					episodeRow(c, s, fmt.Sprintf("fav-%s-%d", ep.EID, i), ep, true, false)
				}
				return
			}
			if len(comments) == 0 {
				emptyState(c, "没有收藏的评论", "在评论区收藏喜欢的评论")
				return
			}
			for i, cm := range comments {
				commentCard(c, s, fmt.Sprintf("favc-%s-%d", cm.ID, i), cm)
			}
		})
	})
	_ = tab
}

func commentCard(c *ui.Context, s *State, key any, cm api.Comment) {
	tk := theme.TokensOf(c)
	card := layout.Block(c.Key(key), layout.BlockProps{Variant: layout.BlockOutlined}).Padding(12).Gap(8)
	card.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if cm.Author.Avatar.Picture.PicURL != "" {
				roundCover(c, fmt.Sprintf("%v-avatar", key), cm.Author.Avatar.Picture.PicURL, 28)
			}
			display.Text(c, cm.Author.Nickname, display.TextProps{Strong: true}).FontSize(13)
			if cm.Pinned {
				display.Tag(c, "置顶", display.TagProps{Size: theme.Small})
			}
			label(c, shortDate(cm.CreatedAt), true)
		})
		if cm.Text != "" {
			display.Text(c, cm.Text, display.TextProps{Rows: 4}).LineHeight(1.6)
		}
		if cm.Episode.Title != "" {
			label(c, "来自："+cm.Episode.Title, true)
		}
		ui.Row(c).Gap(8).Children(func() {
			like := fmt.Sprintf("赞 %d", cm.LikeCount)
			if cm.Liked {
				like = fmt.Sprintf("已赞 %d", cm.LikeCount)
			}
			if action.Button(c, like, action.ButtonProps{Size: theme.Small}).Clicked() {
				s.LikeComment(cm)
			}
			if action.Button(c, "回复", action.ButtonProps{Size: theme.Small}).Clicked() {
				s.SetReplyTo(cm.ID)
				s.SetPlayerExpanded(true)
			}
			if cm.Voice.URL != "" && action.Button(c, "播放语音", action.ButtonProps{Size: theme.Small}).Clicked() {
				voice := cm.Voice.URL
				commentID := cm.ID
				authorCover := cm.Author.Avatar.Picture.PicURL
				s.goDo(func() {
					_ = s.player.Load(player.Item{URL: voice, EID: commentID, Title: "语音评论", Cover: authorCover}, 0)
					s.player.Play()
				})
			}
			collect := "收藏"
			if cm.Collected {
				collect = "取消收藏"
			}
			if action.Button(c, collect, action.ButtonProps{Size: theme.Small}).Clicked() {
				s.ToggleCollectComment(cm)
				if s.Route() == RouteFavorites {
					s.LoadFavorites()
				}
			}
		})
	})
	_ = tk
}

func podcastPage(c *ui.Context, s *State) {
	pod, eps, related, _ := s.PodcastView()
	if pod.PID == "" {
		feedback.Spin(c, feedback.SpinProps{}, nil)
		return
	}
	ui.Row(c).Gap(20).Padding(0, 0, 16, 0).Children(func() {
		cover(c, "podcast-cover", pod.Image.PicURL, 148)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(8).Children(func() {
			display.Text(c, pod.Title, display.TextProps{Strong: true}).FontSize(25)
			label(c, fmt.Sprintf("主播：%s · %d 期 · %s 订阅", pod.Author, pod.EpisodeCount, formatCount(pod.SubscriptionCount)), true)
			if pod.Brief != "" {
				display.Text(c, pod.Brief, display.TextProps{Rows: 2, Type: display.TextSecondary}).LineHeight(1.5)
			}
			ui.Row(c).Gap(8).Children(func() {
				subscribed := strings.Contains(pod.SubscriptionStatus, "SUBSCRIBED")
				label := "订阅"
				if subscribed {
					label = "已订阅"
				}
				if action.Button(c, label, action.ButtonProps{Variant: action.Primary}).Clicked() {
					s.ToggleSubscribe(pod)
				}
				if action.Button(c, "公告", action.ButtonProps{}).Clicked() {
					s.mu.Lock()
					s.modal, s.modalData = ModalBulletin, s.bulletin
					s.mu.Unlock()
				}
				for _, p := range pod.Podcasters {
					if action.Button(c, p.Nickname, action.ButtonProps{Variant: action.Text}).Clicked() {
						s.OpenProfile(p.UID)
					}
				}
			})
		})
	})
	nav.Tabs(c, &s.podcastTab, nav.TabsProps{Items: []nav.TabItem{
		{Label: "单集"}, {Label: "节目详情"}, {Label: "相关节目"},
	}}, func(i int) {
		ui.Column(c).Key(fmt.Sprintf("podcast-tab-%d", i)).FillWidth().Gap(10).Transition(pageFade).Children(func() {
			switch i {
			case 0:
				if len(eps) == 0 {
					emptyState(c, "暂无单集", "")
					break
				}
				for i, ep := range eps {
					episodeRow(c, s, fmt.Sprintf("pe-%s-%d", ep.EID, i), ep, false, false)
				}
			case 1:
				markdown.Markdown(c, htmlToText(pod.Description), markdown.MarkdownProps{})
				var honors []struct {
					Title         string `json:"title"`
					CampaignTitle string `json:"campaignTitle"`
				}
				_ = json.Unmarshal(s.honors, &honors)
				if len(honors) > 0 {
					sectionHeader(c, "节目荣誉", "", nil)
					ui.Row(c).Gap(8).Wrap().Children(func() {
						for _, honor := range honors {
							display.Tag(c, honor.Title+" · "+honor.CampaignTitle, display.TagProps{Size: theme.Small})
						}
					})
				}
			case 2:
				for i, rel := range related {
					podcastCard(c, s, fmt.Sprintf("rel-%s-%d", rel.PID, i), rel, 96)
				}
			}
		})
	})
}

func profilePage(c *ui.Context, s *State) {
	user, stats, played, pods, picks, tab := s.ProfileView()
	if user.UID == "" {
		feedback.Spin(c, feedback.SpinProps{}, nil)
		return
	}
	tk := theme.TokensOf(c)
	self := s.CurrentUser().UID == user.UID

	// Hero card: warm brand wash, avatar, identity and the four counters.
	hero := ui.Column(c).FillWidth().Radius(20).Padding(22).Gap(16).
		Border(1, tk.Border).Transition(pageFade)
	hero.Background(tk.BgContainerSecondary)
	hero.Children(func() {
		ui.Row(c).Gap(20).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Shrink(0).Radius(20).Shadow(0, 12, 32, -4, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
				if user.Avatar.Picture.PicURL != "" {
					roundCover(c, "me", user.Avatar.Picture.PicURL, 96)
				} else {
					display.Avatar(c, user.Nickname, display.AvatarProps{Size: 96})
				}
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					display.Text(c, user.Nickname, display.TextProps{Strong: true}).FontSize(26)
					if user.IPLoc != "" {
						label(c, "IP 属地 "+user.IPLoc, true)
					}
				})
				if user.Bio != "" {
					display.Text(c, user.Bio, display.TextProps{Type: display.TextSecondary}).LineHeight(1.55).FontSize(13)
				} else if self {
					label(c, "还没有填写简介", true)
				}
				ui.Row(c).Gap(8).Padding(0, 8, 0, 0).Children(func() {
					if self {
						dk := theme.TokensOf(c)
						logout := ui.ButtonBase(c.Key("logout-btn")).Height(28).PaddingX(12).Radius(8).
							Cursor(ui.CursorPointer).Background(dk.Error.Alpha(0.12)).
							TextColor(dk.Error).Border(1, dk.Error.Alpha(0.28)).
							Transition(ui.ElementTransition{Duration: 140 * time.Millisecond, Colors: true}).
							Children(func() {
								ui.Text(c, "退出登录").FontSize(12)
							})
						if logout.Clicked() {
							s.AskConfirm("退出登录", "确定要退出当前账号吗？", s.Logout)
						}
					} else {
						follow := "关注"
						if user.Relation == "FOLLOWING" {
							follow = "已关注"
						}
						if action.Button(c, follow, action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
							mode := "FOLLOWING"
							if follow == "已关注" {
								mode = "STRANGE"
							}
							uid := user.UID
							s.goDo(func() { _ = s.client.RelationUpdate(uid, mode) })
							s.LoadProfile(uid)
						}
					}
					if action.Button(c, "贴纸库", action.ButtonProps{Size: theme.Small}).Clicked() {
						s.OpenStickers(user.UID)
					}
					if self && action.Button(c, "收听里程", action.ButtonProps{Size: theme.Small}).Clicked() {
						s.OpenMileage()
					}
				})
			})
		})
		ui.Row(c).Gap(10).Wrap().Children(func() {
			statPill(c, "关注", formatCount(stats.FollowingCount), func() { s.LoadFollow("following", user.UID) })
			statPill(c, "粉丝", formatCount(stats.FollowerCount), func() { s.LoadFollow("follower", user.UID) })
			statPill(c, "订阅", formatCount(stats.SubscriptionCount), nil)
			statPill(c, "收听时长", formatListening(stats.TotalPlayedSeconds), nil)
		})
	})

	nav.Tabs(c, &tab, nav.TabsProps{Items: []nav.TabItem{
		{Label: fmt.Sprintf("最近听过 %d", len(played))},
		{Label: fmt.Sprintf("TA 的播客 %d", len(pods))},
		{Label: fmt.Sprintf("TA 的喜欢 %d", len(picks))},
	}}, func(i int) {
		s.SetProfileTab(i)
		ui.Column(c).Key(fmt.Sprintf("profile-tab-%d", i)).FillWidth().Gap(10).Transition(pageFade).Children(func() {
			switch i {
			case 0:
				if len(played) == 0 {
					emptyState(c, "暂无收听记录", "开始收听后会出现在这里")
					break
				}
				for i, ep := range played {
					episodeRow(c, s, fmt.Sprintf("pl-%s-%d", ep.EID, i), ep, true, true)
				}
			case 1:
				if len(pods) == 0 {
					emptyState(c, "还没有创建播客", "")
					break
				}
				layout.Grid(c, layout.GridProps{MaxItemWidth: 180, MaxColumns: 6}).Children(func() {
					for i, pod := range pods {
						podcastCard(c, s, fmt.Sprintf("op-%s-%d", pod.PID, i), pod, 116)
					}
				})
			case 2:
				if len(picks) == 0 {
					emptyState(c, "还没有喜欢的内容", "")
					break
				}
				for i, pick := range picks {
					pickRow(c, s, fmt.Sprintf("pick-%s-%d", pick.ID, i), pick)
				}
			}
		})
	})
}

func formatListening(seconds int) string {
	if seconds <= 0 {
		return "0 分"
	}
	hours, minutes := seconds/3600, (seconds%3600)/60
	if hours > 0 {
		return fmt.Sprintf("%d 时 %d 分", hours, minutes)
	}
	return fmt.Sprintf("%d 分", minutes)
}

func statPill(c *ui.Context, title, value string, onClick func()) {
	tk := theme.TokensOf(c)
	box := ui.ButtonBase(c.Key("stat-"+title)).Padding(12, 16).Radius(14).
		Background(tk.FillQuaternary).Border(1, tk.Border).Column().Gap(2).AlignItems(ui.Start)
	if onClick != nil {
		box.Cursor(ui.CursorPointer)
		if box.Clicked() {
			onClick()
		}
	}
	if value == "" {
		value = "0"
	}
	box.Children(func() {
		display.Text(c, value, display.TextProps{Strong: true}).FontSize(18)
		label(c, title, true)
	})
}

func pickRow(c *ui.Context, s *State, key any, pick api.Pick) {
	ep := pick.Episode
	block := layout.Block(c.Key(key), layout.BlockProps{Clickable: true, Variant: layout.BlockOutlined}).FillWidth().Padding(12)
	block.Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			cover(c, "pick-cover", episodeCoverURL(ep), 56)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
				display.Text(c, ep.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(14)
				if pick.Story.Text != "" {
					display.Text(c, pick.Story.Text, display.TextProps{Rows: 2, Type: display.TextSecondary}).FontSize(12).LineHeight(1.4)
				}
				label(c, ep.Podcast.Title, true)
			})
			iconButton(c, "pick-play", lucide.Play(), "播放", func() { s.PlayEpisode(ep, true, 0) }, false)
		})
	})
	if block.Clicked() {
		s.OpenEpisode(ep.EID)
	}
}

func settingsPage(c *ui.Context, s *State) {
	pref := s.Preference()
	pageHeading(c, "设置", "偏好、账号与更新")
	tk := theme.TokensOf(c)

	sectionHeader(c, "外观", "", nil)
	ui.Row(c).Gap(8).Padding(0, 0, 8, 0).Width(320).Children(func() {
		sel := field.Select(c, &s.themeMode, field.SelectProps{Options: []field.SelectOption{
			{Value: "system", Label: "跟随系统"},
			{Value: "light", Label: "浅色"},
			{Value: "dark", Label: "深色"},
		}})
		if sel.Changed() {
			s.SetTheme(s.themeMode)
		}
	})

	sectionHeader(c, "隐私偏好", "", nil)
	prefs := []struct {
		label string
		key   string
		value bool
	}{
		{"隐藏最近播放", "isRecentPlayedHidden", pref.IsRecentPlayedHidden},
		{"评论中隐藏收听里程", "isListenMileageHiddenInComment", pref.IsListenMileageHiddenInComment},
		{"隐藏贴纸库", "isStickerLibraryHidden", pref.IsStickerLibraryHidden},
		{"隐藏贴纸墙", "isStickerBoardHidden", pref.IsStickerBoardHidden},
		{"拒绝热门推送", "rejectHotPush", pref.RejectHotPush},
		{"拒绝个性化推荐", "rejectRecommendation", pref.RejectRecommendation},
	}
	for _, item := range prefs {
		ui.Row(c.Key(item.key)).Padding(6, 2).Children(func() {
			ui.Text(c, item.label).Grow(1).TextColor(tk.TextSecondary)
			if choice.Switch(c, &item.value, choice.SwitchProps{}).Label(item.label).Clicked() {
				s.UpdatePreference(item.key, item.value)
			}
		})
	}

	sectionHeader(c, "实验性功能", "", nil)
	speaker, offline := s.Experimental()
	ui.Row(c).Gap(24).Padding(0, 0, 8, 0).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			choice.Switch(c, &speaker, choice.SwitchProps{}).Label("外放")
			label(c, "外放模式", true)
		})
		ui.Row(c).Gap(8).Children(func() {
			choice.Switch(c, &offline, choice.SwitchProps{}).Label("离线")
			label(c, "离线模式", true)
		})
		s.SetExperimental(speaker, offline)
	})

	sectionHeader(c, "通用", "", nil)
	rows := []display.ListItem{
		{Key: "proxy", Label: "HTTP 代理", Icon: lucide.Globe(), Description: "为 GitHub 更新请求设置代理"},
		{Key: "blocked", Label: "小黑屋", Icon: lucide.Shield(), Description: "管理已拉黑的用户"},
		{Key: "logs", Label: "打开日志目录", Icon: lucide.Folder()},
		{Key: "cleanlogs", Label: "清理旧日志", Icon: lucide.Trash2()},
		{Key: "changelog", Label: "更新内容", Icon: lucide.FileText()},
		{Key: "upgrade", Label: "检查更新", Icon: lucide.RefreshCw()},
		{Key: "about", Label: "关于", Icon: lucide.Info()},
		{Key: "logout", Label: "退出登录", Icon: lucide.LogOut(), Danger: true},
	}
	if key := display.List(c, display.ListProps{Items: rows}); key != "" {
		switch key {
		case "proxy":
			s.OpenProxy()
		case "blocked":
			s.OpenBlocked()
		case "logs":
			_ = s.backend.OpenLogDir()
		case "cleanlogs":
			n, err := s.backend.CleanOldLogs()
			if err == nil {
				s.Say(fmt.Sprintf("已清理 %d 个旧日志文件", n))
			}
		case "changelog":
			s.OpenChangelog()
		case "upgrade":
			s.OpenUpgrade()
		case "about":
			s.Navigate(RouteAbout, "", "")
		case "logout":
			s.AskConfirm("退出登录", "确定要退出当前账号吗？", s.Logout)
		}
	}
	label(c, bridge.APP_NAME+" v"+bridge.APP_VERSION+" · 原生 MyGo 版", true)
}

func picksPage(c *ui.Context, s *State) {
	pageHeading(c, "往日精选", "编辑精选历史")
	eps := s.Picks()
	if len(eps) == 0 {
		emptyState(c, "暂无历史精选", "")
		return
	}
	for i, ep := range eps {
		episodeRow(c, s, fmt.Sprintf("pick-%s-%d", ep.EID, i), ep, true, false)
	}
}

func aboutPage(c *ui.Context, s *State) {
	pageHeading(c, "关于 Timbre", "独立构建的第三方小宇宙桌面客户端")
	ui.Column(c).Gap(14).MaxWidth(680).Children(func() {
		markdown.Markdown(c, `## Timbre · 独立原生版

Timbre 是一个完全独立维护的第三方小宇宙桌面客户端：纯 Go 实现，主界面没有 HTML、没有 JavaScript，由 MyGo 与 Lobe MyGo 在 GPU 上绘制；仅在短信登录不可用时，使用系统 WebView 内嵌官方网页版作为备用登录入口。

感谢以下项目提供的参考与基础设施：

- 功能参考：[ultrazg/horizon](https://github.com/ultrazg/horizon)
- 业务接口：[ultrazg/xyz](https://github.com/ultrazg/xyz)
- UI 组件：[Lobe MyGo](https://github.com/lobehub/lobe-mygo)
- 原生框架：[MyGo](https://github.com/egoist/mygo)

本项目仅供个人学习使用，数字内容版权归小宇宙所有。`, markdown.MarkdownProps{})
		if action.Button(c, "更新内容", action.ButtonProps{Variant: action.Primary}).Clicked() {
			s.OpenChangelog()
		}
		label(c, "版本 "+bridge.APP_VERSION, true)
	})
}

func bulletinText(raw json.RawMessage) string {
	var arr []struct {
		Content   string `json:"content"`
		CreatedAt string `json:"createdAt"`
	}
	if json.Unmarshal(raw, &arr) != nil {
		return "暂无公告"
	}
	if len(arr) == 0 {
		return "暂无公告"
	}
	parts := make([]string, 0, len(arr))
	for _, b := range arr {
		parts = append(parts, shortDate(b.CreatedAt)+"  "+htmlToText(b.Content))
	}
	return strings.Join(parts, "\n\n")
}
