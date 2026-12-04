package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/shaoao/timbre/internal/api"
)

func applyTheme(c *ui.Context, s *State) {
	switch s.ThemeMode() {
	case "dark":
		c.SetTheme(theme.Default().Theme(true))
	case "light":
		c.SetTheme(theme.Default().Theme(false))
	default:
		theme.Apply(c)
	}
}

func secondary(c *ui.Context) *theme.Tokens { return theme.TokensOf(c) }

func label(c *ui.Context, text string, muted bool) ui.Element {
	p := display.TextProps{}
	if muted {
		p.Type = display.TextSecondary
	}
	return display.Text(c, text, p).FontSize(theme.TokensOf(c).FontSizeSM)
}

func sectionHeader(c *ui.Context, title string, actionLabel string, onAction func()) {
	tk := theme.TokensOf(c)
	ui.Row(c).Height(32).Shrink(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		display.Text(c, title, display.TextProps{Strong: true}).FontSize(17)
		if actionLabel != "" {
			if action.Button(c, actionLabel, action.ButtonProps{Variant: action.Text, Size: theme.Small}).Clicked() && onAction != nil {
				onAction()
			}
		}
	})
	_ = tk
}

func iconButton(c *ui.Context, key any, icon *ui.SVG, title string, onClick func(), active bool) {
	p := action.ActionIconProps{Size: theme.Small, Title: title, Active: active}
	if action.ActionIcon(c.Key(key), icon, p).Clicked() && onClick != nil {
		onClick()
	}
}

func cover(c *ui.Context, key any, url string, size float32) ui.Element {
	return netimage.Image(c.Key(key), url).Size(size, size).Radius(8)
}

func formatDuration(seconds float64) string {
	if seconds < 0 {
		seconds = 0
	}
	total := int(seconds)
	h, m, sec := total/3600, total%3600/60, total%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}

func formatCount(n int) string {
	switch {
	case n >= 10000:
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	case n > 0:
		return fmt.Sprintf("%d", n)
	default:
		return ""
	}
}

func shortDate(iso string) string {
	if len(iso) >= 10 {
		return iso[:10]
	}
	return iso
}

func episodeCoverURL(ep api.Episode) string {
	if ep.Image.PicURL != "" {
		return ep.Image.PicURL
	}
	return ep.Podcast.Image.PicURL
}

func episodeRow(c *ui.Context, s *State, key any, ep api.Episode, showPodcast bool, compact bool) {
	tk := theme.TokensOf(c)
	coverSize := float32(64)
	if compact {
		coverSize = 52
	}
	row := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).Width(-1).Padding(8).Gap(12)
	row.Children(func() {
		cover(c, "cover", episodeCoverURL(ep), coverSize)
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
			display.Text(c, ep.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(14)
			if showPodcast && ep.Podcast.Title != "" {
				label(c, ep.Podcast.Title, true)
			}
			meta := make([]string, 0, 3)
			if ep.Duration > 0 {
				meta = append(meta, formatDuration(float64(ep.Duration)))
			}
			if ep.CommentCount > 0 {
				meta = append(meta, formatCount(ep.CommentCount)+" 评论")
			}
			if ep.PayType == "PAY_EPISODE" {
				meta = append(meta, "付费")
			}
			if len(meta) > 0 {
				label(c, strings.Join(meta, " · "), true)
			}
		})
		ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			if ep.IsFavorited {
				iconButton(c, "fav", lucide.Heart(), "取消收藏", func() { s.ToggleFavorite(ep) }, true)
			} else {
				iconButton(c, "fav", lucide.Heart(), "收藏", func() { s.ToggleFavorite(ep) }, false)
			}
			iconButton(c, "add", lucide.ListMusic(), "加入播放列表", func() { s.AddToPlaylist(ep) }, false)
			iconButton(c, "detail", lucide.Info(), "单集详情", func() { s.OpenEpisode(ep.EID) }, false)
			iconButton(c, "play", lucide.Play(), "播放", func() { s.PlayEpisode(ep, true, 0) }, false)
		})
	})
	if row.Clicked() {
		s.OpenEpisode(ep.EID)
	}
	_ = tk
}

func podcastCard(c *ui.Context, s *State, key any, pod api.Podcast, size float32) {
	card := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).Width(size + 12).Padding(6).Gap(8).AlignItems(ui.Center)
	card.Children(func() {
		cover(c, "cover", pod.Image.PicURL, size)
		display.Text(c, pod.Title, display.TextProps{Rows: 1}).FontSize(13)
		if pod.SubscriptionCount > 0 {
			label(c, formatCount(pod.SubscriptionCount)+" 人订阅", true)
		}
	})
	if card.Clicked() {
		s.Navigate(RoutePodcast, pod.PID, "")
	}
}

func userRow(c *ui.Context, s *State, key any, user api.User, relation string) {
	tk := theme.TokensOf(c)
	row := ui.Row(c.Key(key)).Padding(8, 4).Gap(10).AlignItems(ui.Center).Children(func() {
		if user.Avatar.Picture.PicURL != "" {
			cover(c, "avatar", user.Avatar.Picture.PicURL, 36)
		} else {
			display.Avatar(c, user.Nickname, display.AvatarProps{Size: 36})
		}
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			display.Text(c, user.Nickname, display.TextProps{Strong: true}).FontSize(14)
			if user.Bio != "" {
				display.Text(c, user.Bio, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(12)
			}
		})
		if relation != "" {
			label(c, relation, true)
		}
		if action.Button(c, "主页", action.ButtonProps{Size: theme.Small}).Clicked() {
			s.OpenProfile(user.UID)
		}
	})
	_ = row
	_ = tk
}

func emptyState(c *ui.Context, title, description string) {
	display.Empty(c, display.EmptyProps{
		Icon: lucide.Inbox(), Title: title, Description: description,
	})
}

func pageHeading(c *ui.Context, title, subtitle string) {
	ui.Column(c).Gap(4).Padding(0, 0, 12, 0).Children(func() {
		display.Text(c, title, display.TextProps{Strong: true}).FontSize(24)
		if subtitle != "" {
			label(c, subtitle, true)
		}
	})
}
