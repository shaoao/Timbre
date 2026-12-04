package app

import (
	"fmt"
	"strings"
	"time"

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
	// Keep only about what the tile shows at, so a long feed of covers does
	// not hold full-resolution bitmaps in memory.
	return netimage.Image(c.Key(key), url, netimage.Options{MaxSide: int(size * 3)}).Size(size, size).Radius(8)
}

// roundCover is the avatar variant, clipped to a circle like the reference.
func roundCover(c *ui.Context, key any, url string, size float32) ui.Element {
	return netimage.Image(c.Key(key), url, netimage.Options{MaxSide: int(size * 3)}).Size(size, size).Radius(size / 2)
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

// relativeDate renders a publish date the way the app does ("3天前").
func relativeDate(iso string) string {
	if iso == "" {
		return ""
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
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d小时前", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%d天前", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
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
				tk := theme.TokensOf(c)
				meta := episodeMeta(ep)
				if date := relativeDate(ep.PubDate); date != "" {
					if meta != "" {
						meta += " · "
					}
					meta += date
				}
				ui.Row(c).Gap(10).AlignItems(ui.Center).Wrap().Children(func() {
					if meta != "" {
						label(c, meta, true)
					}
					if ep.PlayCount > 0 {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, lucide.Headphones()).FontSize(11).TextColor(tk.TextTertiary)
							display.Text(c, formatCount(ep.PlayCount), display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
						})
					}
					if ep.CommentCount > 0 {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, lucide.MessageCircle()).FontSize(11).TextColor(tk.TextTertiary)
							display.Text(c, formatCount(ep.CommentCount), display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
						})
					}
				})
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

// podcastTile is the responsive card used by the fill grids: a square cover
// that stretches to its cell and tips in 3D on hover, then the title and
// subscriber count underneath.
func podcastTile(c *ui.Context, s *State, key any, pod api.Podcast) {
	tk := theme.TokensOf(c)
	card := ui.ButtonBase(c.Key(key)).FillWidth().Column().Gap(7).AlignItems(ui.Start).
		Cursor(ui.CursorPointer).Padding(0, 0, 6, 0).Label("打开节目 " + pod.Title)
	hover := card.AnimateTo("hover", boolFloat(card.Hovered()), ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	card.Children(func() {
		lift := 1 + 0.03*hover
		box := ui.Box(c).FillWidth().AspectRatio(1).Radius(13).Clip().
			TransformOrigin(0.5, 0.5).Perspective(760).
			RotateX(-7*hover).RotateY(9*hover).Scale(lift, lift).
			Shadow(0, 10+16*hover, 30, -8, ui.RGBA(0, 0, 0, 0.28+0.14*hover))
		box.Children(func() {
			netimage.Image(c, pod.Image.PicURL, netimage.Options{MaxSide: 600}).Fill().Fit(ui.Cover)
			if strings.Contains(pod.SubscriptionStatus, "SUBSCRIBED") {
				ui.Row(c).Absolute().Bottom(8).Right(8).Height(22).PaddingX(9).Radius(11).
					AlignItems(ui.Center).Background(tk.Success.Alpha(0.92)).Children(func() {
					display.Text(c, "已订阅", display.TextProps{Strong: true}).
						FontSize(10).TextColor(ui.Hex("#FFFFFF"))
				})
			} else if pod.SubscriptionCount > 0 {
				ui.Row(c).Absolute().Bottom(8).Right(8).Height(22).PaddingX(8).Radius(11).
					AlignItems(ui.Center).Background(ui.RGBA(0, 0, 0, 0.5+0.2*hover)).Children(func() {
					display.Text(c, formatCount(pod.SubscriptionCount)+" 订阅", display.TextProps{}).
						FontSize(10).TextColor(ui.Hex("#FFFFFF"))
				})
			}
		})
		display.Text(c, pod.Title, display.TextProps{Rows: 1, Strong: true}).FontSize(13).
			TextColor(accentOrMuted(card.Hovered(), tk.Text, tk.TextSecondary))
		if pod.SubscriptionCount > 0 {
			label(c, formatCount(pod.SubscriptionCount)+" 人订阅", true)
		}
	})
	if card.Clicked() {
		s.Navigate(RoutePodcast, pod.PID, "")
	}
}

// episodeTile is the responsive episode card for the home grids. Unlike the
// fixed-width shelf card it fills its grid cell, so a row never leaves an
// empty column on the right.
func episodeTile(c *ui.Context, s *State, key any, ep api.Episode, showPodcast bool) {
	tk := theme.TokensOf(c)
	card := layout.Block(c.Key(key), layout.BlockProps{Clickable: true}).FillWidth().Padding(10)
	card.Children(func() {
		ui.Row(c).Gap(11).AlignItems(ui.Start).Children(func() {
			cover(c, "cover", episodeCoverURL(ep), 58)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
				display.Text(c, ep.Title, display.TextProps{Rows: 2, Strong: true}).FontSize(13).LineHeight(1.3)
				if showPodcast && ep.Podcast.Title != "" {
					display.Text(c, ep.Podcast.Title, display.TextProps{Rows: 1, Type: display.TextSecondary}).FontSize(11)
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					if meta := episodeMeta(ep); meta != "" {
						display.Text(c, meta, display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
					}
					if ep.PlayCount > 0 {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, lucide.Headphones()).FontSize(11).TextColor(tk.TextTertiary)
							display.Text(c, formatCount(ep.PlayCount), display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
						})
					}
					if ep.CommentCount > 0 {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, lucide.MessageCircle()).FontSize(11).TextColor(tk.TextTertiary)
							display.Text(c, formatCount(ep.CommentCount), display.TextProps{}).FontSize(11).TextColor(tk.TextTertiary)
						})
					}
				})
			})
		})
	})
	if card.Clicked() {
		s.OpenEpisode(ep.EID)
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
