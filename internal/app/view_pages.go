package app

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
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

	var subs []api.Podcast
	if list := s.Subscriptions(); len(list) > 0 {
		subs = append([]api.Podcast(nil), list...)
		sort.SliceStable(subs, func(i, j int) bool {
			return subs[i].LatestEpisodePubDate > subs[j].LatestEpisodePubDate
		})
		if len(subs) > 12 {
			subs = subs[:12]
		}
	}

	// Every shelf is a fill grid: the columns share the page width, so no
	// section ever leaves an empty strip on the right. Each shelf also only
	// builds while it is near the viewport, keeping long pages light.
	if len(home.EditorPicks) > 0 {
		lazySection(c, s, "home-editor", func() {
			sectionHeaderTrailing(c, "编辑精选", func() {
				if action.Button(c, "查看往日精选", action.ButtonProps{Variant: action.Text, Size: theme.Small}).Clicked() {
					s.Navigate(RoutePicks, "", "")
				}
			})
			layout.Grid(c, layout.GridProps{MaxItemWidth: 300, MaxColumns: 3, Gap: 12}).Children(func() {
				for i, ep := range home.EditorPicks {
					episodeTile(c, s, fmt.Sprintf("editor-%s-%d", ep.EID, i), ep, true)
				}
			})
		})
	}

	if len(home.Recommended) > 0 {
		lazySection(c, s, "home-recommended", func() {
			sectionHeader(c, "精选节目", "", nil)
			layout.Grid(c, layout.GridProps{MaxItemWidth: 150, MaxColumns: 6, Gap: 16}).Children(func() {
				for i, pod := range home.Recommended {
					podcastTile(c, s, fmt.Sprintf("rec-%s-%d", pod.PID, i), pod)
				}
			})
		})
	}

	if len(subs) > 0 {
		lazySection(c, s, "home-updates", func() {
			sectionHeader(c, "订阅更新", "查看全部", func() { s.Navigate(RouteSubscription, "", "") })
			layout.Grid(c, layout.GridProps{MaxItemWidth: 150, MaxColumns: 6, Gap: 16}).Children(func() {
				for i, pod := range subs {
					podcastTile(c, s, fmt.Sprintf("upd-%s-%d", pod.PID, i), pod)
				}
			})
		})
	}

	if played := s.Played(); len(played) > 0 {
		lazySection(c, s, "home-continue", func() {
			sectionHeader(c, "继续收听", "全部", func() { s.Navigate(RouteProfile, "", s.CurrentUser().UID) })
			layout.Grid(c, layout.GridProps{MaxItemWidth: 300, MaxColumns: 3, Gap: 12}).Children(func() {
				for i, ep := range played {
					episodeTile(c, s, fmt.Sprintf("cont-%s-%d", ep.EID, i), ep, true)
				}
			})
		})
	}

	if len(home.Popular) > 0 {
		lazySection(c, s, "home-popular", func() {
			refreshHeader(c, s, "大家都在听", s.RefreshPopular)
			layout.Grid(c, layout.GridProps{MaxItemWidth: 300, MaxColumns: 3, Gap: 12}).Children(func() {
				for i, ep := range home.Popular {
					episodeTile(c, s, fmt.Sprintf("popular-%s-%d", ep.EID, i), ep, true)
				}
			})
		})
	}

	if len(home.Likes) > 0 {
		lazySection(c, s, "home-likes", func() {
			sectionHeaderTrailing(c, "TA 们的喜欢", func() {
				display.Text(c, "共鸣", display.TextProps{}).FontSize(12).TextColor(ui.Hex("#8B7CF6"))
			})
			layout.Grid(c, layout.GridProps{MaxItemWidth: 380, MaxColumns: 2, Gap: 12}).Children(func() {
				for i, pick := range home.Likes {
					likeCard(c, s, fmt.Sprintf("like-%s-%d", pick.ID, i), pick)
				}
			})
		})
	}

	if len(home.NewPodcasts) > 0 {
		lazySection(c, s, "home-new", func() {
			sectionHeader(c, "TA 们开始创作新播客", "", nil)
			layout.Grid(c, layout.GridProps{MaxItemWidth: 300, MaxColumns: 3, Gap: 12}).Children(func() {
				for i, ep := range home.NewPodcasts {
					episodeTile(c, s, fmt.Sprintf("new-%s-%d", ep.EID, i), ep, true)
				}
			})
		})
	}
}

// lazySection builds its content only while it is near the viewport, and
// otherwise reserves the height it last measured. This is what keeps a long
// home feed smooth while scrolling.
func lazySection(c *ui.Context, s *State, key string, build func()) {
	sec := ui.Column(c).Key(key).FillWidth()
	b := sec.Bounds()
	resized := s.viewW != s.lazyW
	if !resized && b.H > 0 && s.viewBottom > 0 &&
		(b.Y+b.H < s.viewTop-320 || b.Y > s.viewBottom+480) {
		sec.Height(b.H)
		return
	}
	if resized {
		s.lazyW = s.viewW
	}
	sec.Children(build)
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
				lazyTileGrid(c, s, "search-podcasts", len(data.Podcasts),
					layout.GridProps{MaxItemWidth: 150, MaxColumns: 6, Gap: 16}, func(i int) {
						pod := data.Podcasts[i]
						podcastTile(c, s, fmt.Sprintf("sp-%s-%d", pod.PID, i), pod)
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
	// Larger square covers than before, sharing the width so the page is a
	// tidy wall of artwork instead of a sparse row with wasted space.
	lazyTileGrid(c, s, "subs-grid", len(podcasts),
		layout.GridProps{MaxItemWidth: 200, MaxColumns: 6, Gap: 20}, func(i int) {
			pod := podcasts[i]
			podcastTile(c, s, fmt.Sprintf("sub-%s-%d", pod.PID, i), pod)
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
				lazyRows(c, s, "fav-episodes", len(eps), 20, func(i int) {
					ep := eps[i]
					episodeRow(c, s, fmt.Sprintf("fav-%s-%d", ep.EID, i), ep, true, false)
				})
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
	commentRow(c, s, key, cm, 0)
}

// commentRow is one comment and, when expanded, its replies. Depth 0 is a
// top-level comment; replies are indented under it. There is no card surface:
// comments sit directly on the page background.
func commentRow(c *ui.Context, s *State, key any, cm api.Comment, depth int) {
	tk := theme.TokensOf(c)
	pad := float32(10)
	if depth > 0 {
		pad = 6
	}
	ui.Column(c).Key(key).FillWidth().Padding(pad, pad, pad, pad).Gap(6).Children(func() {
		ui.Row(c).Gap(9).AlignItems(ui.Start).Children(func() {
			if cm.Author.Avatar.Picture.PicURL != "" {
				roundCover(c, "av", cm.Author.Avatar.Picture.PicURL, boolSize(depth == 0, 32, 26))
			} else {
				display.Avatar(c, cm.Author.Nickname, display.AvatarProps{Size: boolSize(depth == 0, 32, 26)})
			}
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(5).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
					display.Text(c, cm.Author.Nickname, display.TextProps{Strong: true}).FontSize(12).
						TextColor(tk.TextSecondary)
					if cm.Pinned {
						display.Tag(c, "置顶", display.TagProps{Size: theme.Small})
					}
					if cm.IPLoc != "" {
						ipBadge(c, cm.IPLoc)
					}
					label(c, relativeDate(cm.CreatedAt), true)
				})
				commentBody(c, s, cm.Text)
				commentActions(c, s, cm, key)
				commentReplies(c, s, key, cm)
			})
		})
	})
}

// commentBody shows the text, lifting a leading "12:34" into an underlined,
// clickable seek chip as Xiaoyuzhou does.
func commentBody(c *ui.Context, s *State, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	m := timestampLeadRE.FindStringSubmatch(text)
	if m == nil {
		display.Text(c, text, display.TextProps{Rows: 12}).FontSize(13).LineHeight(1.65)
		return
	}
	rest := strings.TrimSpace(m[7])
	var secs float64
	clock := ""
	if m[2] != "" {
		clock = fmt.Sprintf("%s:%s:%s", m[2], m[3], m[4])
		h, _ := strconv.Atoi(m[2])
		mi, _ := strconv.Atoi(m[3])
		se, _ := strconv.Atoi(m[4])
		secs = float64(h*3600 + mi*60 + se)
	} else {
		clock = fmt.Sprintf("%s:%s", m[5], m[6])
		mi, _ := strconv.Atoi(m[5])
		se, _ := strconv.Atoi(m[6])
		secs = float64(mi*60 + se)
	}
	accent := ui.Hex("#8B7CF6")
	ui.Row(c).Gap(6).AlignItems(ui.Start).Wrap().Children(func() {
		b := ui.ButtonBase(c.Key("c-ts")).Height(20).PaddingX(3).Radius(4).Cursor(ui.CursorPointer).
			Label("跳转到 " + clock)
		b.Children(func() {
			display.Text(c, clock, display.TextProps{Strong: true, Underline: true}).
				FontSize(12.5).TextColor(accent)
		})
		if b.Clicked() {
			s.player.Seek(secs + 0.05)
		}
		if rest != "" {
			display.Text(c, rest, display.TextProps{Rows: 12}).FontSize(13).LineHeight(1.65).Grow(1).Basis(0)
		}
	})
}

func ipBadge(c *ui.Context, loc string) {
	tk := theme.TokensOf(c)
	ui.Row(c).Height(17).PaddingX(5).Radius(4).AlignItems(ui.Center).
		Background(tk.FillTertiary).Children(func() {
		display.Text(c, "IP属地："+loc, display.TextProps{}).FontSize(9.5).TextColor(tk.TextTertiary)
	})
}

func boolSize(b bool, yes, no float32) float32 {
	if b {
		return yes
	}
	return no
}

// commentActions shows like, reply and collect as quiet icon controls, as the
// reference client does, with a count only where it matters.
func commentActions(c *ui.Context, s *State, cm api.Comment, key any) {
	tk := theme.TokensOf(c)
	ui.Row(c).Gap(4).AlignItems(ui.Center).Padding(2, 0, 0, 0).Children(func() {
		commentIcon(c, s, fmt.Sprintf("%v-like", key), lucide.Heart(), formatCount(cm.LikeCount), cm.Liked, func() {
			s.LikeComment(cm)
		})
		commentIcon(c, s, fmt.Sprintf("%v-reply", key), lucide.MessageCircle(), "", false, func() {
			s.SetReplyTo(cm.ID)
			s.SetPlayerExpanded(true)
			s.SetPlayerTab(1)
		})
		commentIcon(c, s, fmt.Sprintf("%v-collect", key), lucide.Bookmark(), "", cm.Collected, func() {
			s.ToggleCollectComment(cm)
			if s.Route() == RouteFavorites {
				s.LoadFavorites()
			}
		})
		if cm.Voice.URL != "" {
			commentIcon(c, s, fmt.Sprintf("%v-voice", key), lucide.Play(), formatDuration(float64(cm.Voice.Duration)), false, func() {
				voice := cm.Voice.URL
				commentID := cm.ID
				authorCover := cm.Author.Avatar.Picture.PicURL
				s.goDo(func() {
					_ = s.player.Load(player.Item{URL: voice, EID: commentID, Title: "语音评论", Cover: authorCover}, 0)
					s.player.Play()
				})
			})
		}
	})
	_ = tk
}

func commentIcon(c *ui.Context, s *State, key any, icon *ui.SVG, count string, active bool, onClick func()) {
	tk := theme.TokensOf(c)
	tint := tk.TextTertiary
	if active {
		tint = tk.Error
	}
	b := ui.ButtonBase(c.Key(key)).Height(24).PaddingX(6).Radius(7).Row().Gap(4).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Transition(ui.ElementTransition{Duration: 130 * time.Millisecond, Colors: true})
	if b.Hovered() {
		b.Background(tk.FillSecondary)
	}
	b.Children(func() {
		ui.Icon(c, icon).FontSize(13).TextColor(tint)
		if count != "" && count != "0" {
			display.Text(c, count, display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
		}
	})
	if b.Clicked() && onClick != nil {
		onClick()
	}
}

// commentReplies shows a tinted preview of the thread while folded, and the
// full replies once opened.
func commentReplies(c *ui.Context, s *State, key any, cm api.Comment) {
	tk := theme.TokensOf(c)
	replies, open, loading := s.Replies(cm)
	total := cm.ReplyCount
	if total < len(replies) {
		total = len(replies)
	}
	if total == 0 && len(replies) == 0 {
		return
	}
	accent := ui.Hex("#8B7CF6")
	if !open {
		preview := replies
		if len(preview) > 2 {
			preview = preview[:2]
		}
		block := ui.ButtonBase(c.Key(fmt.Sprintf("%v-replies", key))).FillWidth().Column().
			AlignItems(ui.Start).Gap(3).Padding(8, 10).Radius(10).
			Background(accent.Alpha(0.07)).Cursor(ui.CursorPointer).
			Label(fmt.Sprintf("展开 %d 条回复", total))
		block.Children(func() {
			for _, reply := range preview {
				display.Text(c, fmt.Sprintf("%s：%s", reply.Author.Nickname, reply.Text),
					display.TextProps{Rows: 1}).FontSize(11.5).LineHeight(1.5).TextColor(tk.TextSecondary)
			}
			ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
				display.Text(c, fmt.Sprintf("共 %d 条回复", total), display.TextProps{}).
					FontSize(11).TextColor(accent)
				ui.Icon(c, lucide.ChevronRight()).FontSize(11).TextColor(accent)
			})
		})
		if block.Clicked() {
			s.ToggleReplies(cm)
		}
		return
	}
	ui.Column(c).FillWidth().Gap(2).Padding(0, 0, 0, 4).Children(func() {
		if loading && len(replies) == 0 {
			feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
		}
		for i, reply := range replies {
			commentRow(c, s, fmt.Sprintf("%v-r-%s-%d", key, reply.ID, i), reply, 1)
		}
		collapse := ui.ButtonBase(c.Key(fmt.Sprintf("%v-fold", key))).Height(22).PaddingX(4).
			Row().Gap(3).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label("收起回复")
		collapse.Children(func() {
			ui.Icon(c, lucide.ChevronUp()).FontSize(11).TextColor(accent)
			display.Text(c, "收起回复", display.TextProps{}).FontSize(11).TextColor(accent)
		})
		if collapse.Clicked() {
			s.ToggleReplies(cm)
		}
	})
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
			label(c, fmt.Sprintf("主播：%s · %d 期 · %s 订阅", pod.Author, pod.EpisodeCount, formatFullCount(pod.SubscriptionCount)), true)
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
				lazyRows(c, s, "podcast-episodes", len(eps), 20, func(i int) {
					ep := eps[i]
					episodeRow(c, s, fmt.Sprintf("pe-%s-%d", ep.EID, i), ep, false, false)
				})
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
				lazyTileGrid(c, s, "related-podcasts", len(related),
					layout.GridProps{MaxItemWidth: 150, MaxColumns: 6, Gap: 16}, func(i int) {
						rel := related[i]
						podcastTile(c, s, fmt.Sprintf("rel-%s-%d", rel.PID, i), rel)
					})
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
			statPill(c, "订阅", formatCount(stats.SubscriptionCount), func() { s.LoadProfileSubscriptions(user.UID) })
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
				lazyTileGrid(c, s, "owned-podcasts", len(pods),
					layout.GridProps{MaxItemWidth: 180, MaxColumns: 6, Gap: 18}, func(i int) {
						pod := pods[i]
						podcastTile(c, s, fmt.Sprintf("op-%s-%d", pod.PID, i), pod)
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
	pageHeading(c, "往日精选", "编辑每天挑出的单集，向下滑会继续加载")
	days, more, busy := s.PickDays()
	if len(days) == 0 {
		if busy {
			ui.Column(c).FillWidth().Padding(50, 0).AlignItems(ui.Center).Gap(10).Children(func() {
				feedback.Spin(c, feedback.SpinProps{Size: theme.Large}, nil)
				label(c, "正在翻出往日的精选…", true)
			})
			return
		}
		emptyState(c, "暂无历史精选", "")
		return
	}
	lazyRows(c, s, "pick-days", len(days), 6, func(i int) {
		renderPickDay(c, s, i, days[i])
	})
	end := ui.Box(c).FillWidth().Height(1)
	if more && !busy && end.Bounds().Y > 0 && end.Bounds().Y < s.viewBottom+400 {
		s.LoadMorePicks()
	}
	if busy {
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(14, 0).Children(func() {
			feedback.Spin(c, feedback.SpinProps{Size: theme.Small}, nil)
		})
	} else if !more {
		ui.Row(c).FillWidth().Justify(ui.Center).Padding(14, 0).Children(func() {
			label(c, "— 已经到最早的一天了 —", true)
		})
	}
}

func renderPickDay(c *ui.Context, s *State, index int, day pickDay) {
	tk := theme.TokensOf(c)
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Padding(6, 0, 0, 0).Children(func() {
		ui.Box(c).Size(4, 18).Radius(2).Background(ui.Hex("#8B7CF6"))
		display.Text(c, formatPickDate(day.Date), display.TextProps{Strong: true}).FontSize(20)
		label(c, fmt.Sprintf("共 %d 期", len(day.Picks)), true)
		ui.Box(c).Grow(1)
	})
	layout.Grid(c, layout.GridProps{MaxItemWidth: 430, MaxColumns: 2, Gap: 12}).Children(func() {
		for j, item := range day.Picks {
			pickDayCard(c, s, fmt.Sprintf("pd-%d-%d", index, j), item)
		}
	})
	_ = tk
}

// pickDayCard is one editorial pick with the editor's comment, styled with the
// violet accent the reference uses for 精选.
func pickDayCard(c *ui.Context, s *State, key any, item pickItem) {
	tk := theme.TokensOf(c)
	accent := ui.Hex("#8B7CF6")
	ep := item.Episode
	card := ui.ButtonBase(c.Key(key)).FillWidth().Row().Gap(12).Padding(10).Radius(14).
		Cursor(ui.CursorPointer).AlignItems(ui.Start).Transition(popTransition).Label("打开单集 " + ep.Title)
	if card.Hovered() {
		card.Background(tk.FillSecondary)
	}
	card.Children(func() {
		ui.Box(c).Shrink(0).Radius(10).Shadow(0, 8, 22, -8, ui.RGBA(0, 0, 0, 0.26)).Children(func() {
			cover(c, "cover", episodeCoverURL(ep), 88)
		})
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
			display.Text(c, ep.Title, display.TextProps{Rows: 2, Strong: true}).FontSize(14).
				LineHeight(1.35).TextColor(accent)
			label(c, fmt.Sprintf("%s · %s", ep.Podcast.Title, formatDuration(float64(ep.Duration))), true)
			if text := strings.TrimSpace(item.Comment.Text); text != "" {
				ui.Row(c).Gap(7).AlignItems(ui.Start).Padding(6, 6).Radius(9).
					Background(accent.Alpha(0.08)).Children(func() {
					if item.Comment.Author.Avatar.Picture.PicURL != "" {
						roundCover(c, "qav", item.Comment.Author.Avatar.Picture.PicURL, 18)
					}
					display.Text(c, "“"+text+"”", display.TextProps{Rows: 2}).FontSize(11.5).
						LineHeight(1.55).TextColor(tk.TextSecondary).Grow(1).Basis(0)
				})
			}
		})
	})
	if card.Clicked() {
		s.OpenEpisode(ep.EID)
	}
}

// formatPickDate turns "2026-12-04" into "12月4日 · 周四".
func formatPickDate(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		if len(iso) >= 10 {
			return iso[:10]
		}
		return iso
	}
	week := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[int(t.Weekday())]
	return fmt.Sprintf("%d月%d日 · %s", int(t.Month()), t.Day(), week)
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
