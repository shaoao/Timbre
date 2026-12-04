package app

import (
	"encoding/json"
	"fmt"
	"strings"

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
	pageHeading(c, "发现", "为你精选的播客与单集")
	if home.Loading && len(home.Popular) == 0 {
		feedback.Spin(c, feedback.SpinProps{Size: theme.Large}, nil)
		return
	}

	if len(home.Popular) > 0 {
		sectionHeader(c, "大家都在听", "换一换", s.RefreshPopular)
		ui.ScrollHorizontal(c).Height(150).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.Popular {
					episodeRow(c, s, fmt.Sprintf("popular-%s-%d", ep.EID, i), ep, true, true)
				}
			})
		})
	}
	if len(home.EditorPicks) > 0 {
		sectionHeader(c, "编辑精选", "", nil)
		ui.ScrollHorizontal(c).Height(150).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.EditorPicks {
					episodeRow(c, s, fmt.Sprintf("editor-%s-%d", ep.EID, i), ep, true, true)
				}
			})
		})
	}
	if len(home.Recommended) > 0 {
		sectionHeader(c, "精选节目", "", nil)
		ui.ScrollHorizontal(c).Height(180).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				for i, pod := range home.Recommended {
					podcastCard(c, s, fmt.Sprintf("rec-%s-%d", pod.PID, i), pod, 112)
				}
			})
		})
	}
	if len(home.Likes) > 0 {
		sectionHeader(c, "TA 们的喜欢", "", nil)
		ui.ScrollHorizontal(c).Height(150).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, pick := range home.Likes {
					ep := pick.Episode
					episodeRow(c, s, fmt.Sprintf("like-%s-%d", ep.EID, i), ep, true, true)
				}
			})
		})
	}
	if len(home.NewPodcasts) > 0 {
		sectionHeader(c, "TA 们开始创作新播客", "", nil)
		ui.ScrollHorizontal(c).Height(150).Children(func() {
			ui.Row(c).Gap(10).Children(func() {
				for i, ep := range home.NewPodcasts {
					episodeRow(c, s, fmt.Sprintf("new-%s-%d", ep.EID, i), ep, true, true)
				}
			})
		})
	}
}

func searchPage(c *ui.Context, s *State) {
	data, keyword, tab := s.SearchView()
	pageHeading(c, "搜索", "搜索节目、单集与用户")
	input := field.Input(c, &s.keyword, field.InputProps{
		Placeholder: "输入关键词，回车搜索", Prefix: lucide.Search(),
	})
	if action.Button(c, "搜索", action.ButtonProps{Variant: action.Primary}).Clicked() || input.Submitted() {
		s.Search(s.keyword)
	}
	if keyword == "" {
		emptyState(c, "搜索小宇宙", "输入关键词开始搜索")
		return
	}
	if data.Loading {
		feedback.Spin(c, feedback.SpinProps{}, nil)
		return
	}
	items := []nav.TabItem{
		{Label: fmt.Sprintf("节目 %d", len(data.Podcasts))},
		{Label: fmt.Sprintf("单集 %d", len(data.Episodes))},
		{Label: fmt.Sprintf("用户 %d", len(data.Users))},
	}
	nav.Tabs(c, &s.searchTab, nav.TabsProps{Items: items}, func(i int) {
		switch i {
		case 0:
			if len(data.Podcasts) == 0 {
				emptyState(c, "没有找到节目", "换个关键词试试")
			}
			for i, pod := range data.Podcasts {
				podcastCard(c, s, fmt.Sprintf("sp-%s-%d", pod.PID, i), pod, 80)
			}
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
	_ = tab
}

func commentCard(c *ui.Context, s *State, key any, cm api.Comment) {
	tk := theme.TokensOf(c)
	card := layout.Block(c.Key(key), layout.BlockProps{Variant: layout.BlockOutlined}).Padding(12).Gap(8)
	card.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if cm.Author.Avatar.Picture.PicURL != "" {
				cover(c, "avatar", cm.Author.Avatar.Picture.PicURL, 28)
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
			if action.Button(c, fmt.Sprintf("赞 %d", cm.LikeCount), action.ButtonProps{Size: theme.Small}).Clicked() {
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
			if action.Button(c, "取消收藏", action.ButtonProps{Size: theme.Small}).Clicked() {
				s.goDo(func() {
					if err := s.client.CommentCollectRemove(cm.ID); err != nil {
						s.Say("操作失败：" + err.Error())
					}
					s.LoadFavorites()
				})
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
		switch i {
		case 0:
			if len(eps) == 0 {
				emptyState(c, "暂无单集", "")
				return
			}
			for i, ep := range eps {
				episodeRow(c, s, fmt.Sprintf("pe-%s-%d", ep.EID, i), ep, false, false)
			}
		case 1:
			markdown.Markdown(c, pod.Description, markdown.MarkdownProps{})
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
}

func profilePage(c *ui.Context, s *State) {
	user := s.CurrentUser()
	stats := s.Stats()
	ui.Row(c).Gap(20).Padding(0, 0, 16, 0).Children(func() {
		if user.Avatar.Picture.PicURL != "" {
			cover(c, "me", user.Avatar.Picture.PicURL, 96)
		} else {
			display.Avatar(c, user.Nickname, display.AvatarProps{Size: 96})
		}
		ui.Column(c).Grow(1).Gap(6).Children(func() {
			display.Text(c, user.Nickname, display.TextProps{Strong: true}).FontSize(23)
			if user.Bio != "" {
				display.Text(c, user.Bio, display.TextProps{Type: display.TextSecondary}).LineHeight(1.5)
			}
			label(c, fmt.Sprintf("关注 %d · 粉丝 %d · 订阅 %d", stats.FollowingCount, stats.FollowerCount, stats.SubscriptionCount), true)
			ui.Row(c).Gap(8).Children(func() {
				if action.Button(c, "收听里程", action.ButtonProps{}).Clicked() {
					s.OpenMileage()
				}
				if action.Button(c, "贴纸库", action.ButtonProps{}).Clicked() {
					s.OpenStickers(user.UID)
				}
				if action.Button(c, "关注", action.ButtonProps{}).Clicked() {
					s.LoadFollow("following", user.UID)
				}
				if action.Button(c, "粉丝", action.ButtonProps{}).Clicked() {
					s.LoadFollow("follower", user.UID)
				}
				if action.Button(c, "退出登录", action.ButtonProps{Size: theme.Small}).Clicked() {
					s.AskConfirm("退出登录", "确定要退出当前账号吗？", s.Logout)
				}
			})
		})
	})
	sectionHeader(c, "最近听过", "全部", func() { s.LoadPlayed(user.UID) })
	played := s.Played()
	if len(played) == 0 {
		label(c, "暂无收听记录", true)
	} else {
		for i, ep := range played {
			episodeRow(c, s, fmt.Sprintf("pl-%s-%d", ep.EID, i), ep, true, true)
		}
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

Timbre 是一个完全独立维护的第三方小宇宙桌面客户端：纯 Go 实现，没有 WebView、没有 JavaScript，界面由 MyGo 与 Lobe MyGo 在 GPU 上绘制。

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
		parts = append(parts, shortDate(b.CreatedAt)+"  "+b.Content)
	}
	return strings.Join(parts, "\n\n")
}
