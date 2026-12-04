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

func boolFloat(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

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

func iconButton(c *ui.Context, key any, icon *ui.SVG, title string, onClick func(), active bool, disabled ...bool) {
	p := action.ActionIconProps{Size: theme.Small, Title: title, Active: active}
	b := action.ActionIcon(c.Key(key), icon, p)
	if len(disabled) > 0 && disabled[0] {
		b.Disabled(true)
		return
	}
	if b.Clicked() && onClick != nil {
		onClick()
	}
}

func cover(c *ui.Context, key any, url string, size float32) ui.Element {
	return netimage.Image(c.Key(key), url).Size(size, size).Radius(8)
}

// roundCover is the avatar variant, clipped to a circle like the reference.
func roundCover(c *ui.Context, key any, url string, size float32) ui.Element {
	return netimage.Image(c.Key(key), url).Size(size, size).Radius(size / 2)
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

func episodeMeta(ep api.Episode) string {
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
	return strings.Join(meta, " · ")
}

// episodeRow is the full-width row used by vertical lists.
func episodeRow(c *ui.Context, s *State, key any, ep api.Episode, showPodcast bool, compact bool) {
	coverSize := float32(64)
	height := float32(84)
	if compact {
		coverSize = 52
		height = 72
	}
	row := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).FillWidth().Height(height).Padding(8, 10)
	row.Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			cover(c, "cover", episodeCoverURL(ep), coverSize)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
				display.Text(c, ep.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(14)
				if showPodcast && ep.Podcast.Title != "" {
					display.Text(c, ep.Podcast.Title, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(12)
				}
				if meta := episodeMeta(ep); meta != "" {
					label(c, meta, true)
				}
			})
			ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
				iconButton(c, "fav", lucide.Heart(), "收藏", func() { s.ToggleFavorite(ep) }, ep.IsFavorited)
				iconButton(c, "add", lucide.ListMusic(), "加入播放列表", func() { s.AddToPlaylist(ep) }, false)
				iconButton(c, "detail", lucide.Info(), "单集详情", func() { s.OpenEpisode(ep.EID) }, false)
				iconButton(c, "play", lucide.Play(), "播放", func() { s.PlayEpisode(ep, true, 0) }, false)
			})
		})
	})
	if row.Clicked() {
		s.OpenEpisode(ep.EID)
	}
}

// episodeCard is the fixed-width card used by the horizontal shelves on the
// home page. A full-width row inside a horizontal scroll has no width to
// fill, which used to squeeze the title into a vertical strip.
func episodeCard(c *ui.Context, s *State, key any, ep api.Episode, width float32) {
	card := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).Width(width).Height(96).Shrink(0).Padding(10)
	card.Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			cover(c, "cover", episodeCoverURL(ep), 56)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
				display.Text(c, ep.Title, display.TextProps{Rows: 2, Strong: true}).FontSize(13).LineHeight(1.25)
				if ep.Podcast.Title != "" {
					display.Text(c, ep.Podcast.Title, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(12)
				}
				if meta := episodeMeta(ep); meta != "" {
					label(c, meta, true)
				}
			})
		})
	})
	if card.Clicked() {
		s.OpenEpisode(ep.EID)
	}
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
	row := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).FillWidth().Padding(8, 4)
	row.Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if user.Avatar.Picture.PicURL != "" {
				roundCover(c, fmt.Sprintf("%v-avatar", key), user.Avatar.Picture.PicURL, 36)
			} else {
				display.Avatar(c, user.Nickname, display.AvatarProps{Size: 36})
			}
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
				display.Text(c, user.Nickname, display.TextProps{Strong: true}).FontSize(14)
				if user.Bio != "" {
					display.Text(c, user.Bio, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(12)
				}
			})
			if relation != "" {
				label(c, relation, true)
			}
		})
	})
	if row.Clicked() {
		s.OpenProfile(user.UID)
	}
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
