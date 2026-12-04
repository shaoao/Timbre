package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// normalize flattens the nested shapes some upstream endpoints use.
func (l *List) normalize() {
	if len(l.Data) == 0 || l.Data[0] != '{' {
		return
	}
	var nested map[string]json.RawMessage
	if json.Unmarshal(l.Data, &nested) != nil {
		return
	}
	if arr, ok := nested["data"]; ok {
		l.Data = arr
	}
	for _, key := range []string{"loadMoreKey", "nextKey"} {
		if v, ok := nested[key]; ok && len(l.LoadMoreKey) == 0 {
			l.LoadMoreKey = v
		}
	}
}

type DiscoveryItem struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// List is the shape shared by most paginated endpoints.
type List struct {
	Data        json.RawMessage `json:"data"`
	LoadMoreKey json.RawMessage `json:"loadMoreKey"`
	TotalCount  int             `json:"totalCount"`
	Total       int             `json:"total"`
}

func (c *Client) Profile() (User, error) {
	var u User
	if err := c.Call("profile", map[string]any{}, &u); err != nil {
		return u, err
	}
	// An empty UID means the response shape changed; reporting it keeps a
	// half-parsed profile from being treated as a finished login.
	if u.UID == "" {
		return u, errors.New("个人资料响应缺少用户信息")
	}
	return u, nil
}

func (c *Client) GetProfile(uid string) (User, error) {
	var u User
	err := c.Call("get_profile", map[string]string{"uid": uid}, &u)
	return u, err
}

func (c *Client) UserStats(uid string) (UserStats, error) {
	var s UserStats
	err := c.Call("user_stats", map[string]string{"uid": uid}, &s)
	return s, err
}

func (c *Client) PreferenceGet() (Preference, error) {
	var p Preference
	err := c.Call("user_preference_get", map[string]any{}, &p)
	return p, err
}

func (c *Client) PreferenceUpdate(typ string, flag bool) error {
	_, err := c.Raw("user_preference_update", map[string]any{"type": typ, "flag": flag})
	return err
}

func (c *Client) Discovery(key string) ([]DiscoveryItem, error) {
	var items []DiscoveryItem
	err := c.Call("discovery", map[string]string{"loadMoreKey": key}, &items)
	return items, err
}

func (c *Client) RefreshEpisodeRecommend() (json.RawMessage, error) {
	return c.Raw("refresh_episode_recommend", map[string]any{})
}

func (c *Client) PodcastDetail(pid string) (Podcast, error) {
	var p Podcast
	err := c.Call("podcast_detail", map[string]string{"pid": pid}, &p)
	return p, err
}

func (c *Client) PodcastRelated(pid string) ([]Podcast, error) {
	var list []Podcast
	err := c.Call("podcast_related", map[string]string{"pid": pid}, &list)
	return list, err
}

func (c *Client) PodcastBulletin(pid string) (json.RawMessage, error) {
	return c.Raw("podcast_bulletin", map[string]string{"pid": pid})
}

func (c *Client) PodcastHonors(pid string) (json.RawMessage, error) {
	return c.Raw("podcast_honor_list", map[string]string{"pid": pid})
}

func (c *Client) PodcastInfo(pid string) (json.RawMessage, error) {
	return c.Raw("podcast_get_info", map[string]string{"pid": pid})
}

func (c *Client) OwnedPodcasts(uid string) ([]Podcast, error) {
	var list []Podcast
	err := c.Call("owned_podcasts", map[string]string{"uid": uid}, &list)
	return list, err
}

func (c *Client) EpisodeList(pid, order string, loadMoreKey any) (List, error) {
	// Xiaoyuzhou's episode list only accepts the lowercase "desc" and "asc";
	// anything else is rejected with a 400, which used to leave every podcast
	// page showing "暂无单集".
	order = strings.ToLower(strings.TrimSpace(order))
	if order != "asc" {
		order = "desc"
	}
	payload := map[string]any{"pid": pid, "order": order}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("episode_list", payload, &list)
	return list, err
}

func (c *Client) EpisodeDetail(eid string) (Episode, error) {
	var ep Episode
	err := c.Call("episode_detail", map[string]string{"eid": eid}, &ep)
	return ep, err
}

type PlayProgress struct {
	EID      string  `json:"eid"`
	PID      string  `json:"pid"`
	Progress float64 `json:"progress"`
	PlayedAt string  `json:"playedAt"`
}

func (c *Client) EpisodeProgress(eids []string) ([]PlayProgress, error) {
	var list []PlayProgress
	err := c.Call("episode_play_progress", map[string]any{"eids": eids}, &list)
	return list, err
}

func (c *Client) EpisodeProgressUpdate(eid, pid string, progress float64) error {
	playedAt := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	_, err := c.Raw("episode_play_progress_update", map[string]any{
		"data": []PlayProgress{{EID: eid, PID: pid, Progress: progress, PlayedAt: playedAt}},
	})
	return err
}

func (c *Client) EpisodeClap(eid string, timestamp, duration float64) error {
	_, err := c.Raw("episode_clap_create", map[string]any{
		"eid": eid, "timestamp": timestamp, "duration": duration,
	})
	return err
}

func (c *Client) LiveCount(eid string) (json.RawMessage, error) {
	return c.Raw("episode_live_count", map[string]string{"eid": eid})
}

func (c *Client) LiveStatsReport(eid, pid string) error {
	_, err := c.Raw("live_stats_report", map[string]string{"eid": eid, "pid": pid})
	return err
}

func (c *Client) Search(keyword, typ string, loadMoreKey any) (List, error) {
	payload := map[string]any{"keyword": keyword, "type": typ}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("search", payload, &list)
	return list, err
}

func (c *Client) Subscription(uid string, loadMoreKey any) (List, error) {
	payload := map[string]any{}
	if uid != "" {
		payload["uid"] = uid
	}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("/subscription", payload, &list)
	return list, err
}

func (c *Client) SubscriptionUpdate(pid, mode string) error {
	_, err := c.Raw("/subscription_update", map[string]string{"pid": pid, "mode": mode})
	return err
}

func (c *Client) FavoriteEpisodeList() ([]Episode, error) {
	var list []Episode
	err := c.Call("favorite_episode_list", map[string]any{}, &list)
	return list, err
}

func (c *Client) FavoriteEpisodeUpdate(eid string, favorited bool) error {
	_, err := c.Raw("favorite_episode_update", map[string]any{"eid": eid, "favorited": favorited})
	return err
}

func (c *Client) CommentCollectList(loadMoreKey any) (List, error) {
	payload := map[string]any{}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("comment_collect_list", payload, &list)
	return list, err
}

func (c *Client) CommentCollectRemove(id string) error {
	_, err := c.Raw("comment_collect_remove", map[string]string{"commentId": id})
	return err
}

func (c *Client) CommentPrimary(order, ownerID, ownerType string, loadMoreKey any) (List, error) {
	payload := map[string]any{
		"order": order,
		"owner": map[string]string{"id": ownerID, "type": ownerType},
	}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("comment_primary", payload, &list)
	return list, err
}

func (c *Client) CommentThread(primaryID, order string) (List, error) {
	var list List
	err := c.Call("comment_thread", map[string]string{
		"primaryCommentId": primaryID, "order": order,
	}, &list)
	return list, err
}

func (c *Client) CommentCreate(text, ownerID, ownerType, replyTo string) (json.RawMessage, error) {
	payload := map[string]any{"text": text, "id": ownerID, "type": ownerType}
	if replyTo != "" {
		payload["replyToCommentId"] = replyTo
	}
	return c.Raw("comment_create", payload)
}

func (c *Client) CommentRemove(id string) error {
	_, err := c.Raw("comment_remove", map[string]string{"commentId": id})
	return err
}

func (c *Client) CommentCollectCreate(id string) error {
	_, err := c.Raw("comment_collect_create", map[string]string{"commentId": id})
	return err
}

func (c *Client) CommentLikeUpdate(id string, liked bool) error {
	_, err := c.Raw("comment_like_update", map[string]any{
		"id": id, "liked": liked, "type": "COMMENT",
	})
	return err
}

func (c *Client) FollowingList(uid string) ([]User, error) {
	var list []User
	err := c.Call("following_list", map[string]string{"uid": uid}, &list)
	return list, err
}

func (c *Client) FollowerList(uid string) ([]User, error) {
	var list []User
	err := c.Call("follower_list", map[string]string{"uid": uid}, &list)
	return list, err
}

func (c *Client) RelationUpdate(uid, relation string) error {
	_, err := c.Raw("relation_update", map[string]string{"uid": uid, "relation": relation})
	return err
}

func (c *Client) BlockedList() ([]User, error) {
	var list []User
	err := c.Call("blocked_user_lists", map[string]any{}, &list)
	return list, err
}

func (c *Client) BlockedCreate(uid string) error {
	_, err := c.Raw("blocked_user_create", map[string]string{"uid": uid})
	return err
}

func (c *Client) BlockedRemove(uid string) error {
	_, err := c.Raw("blocked_user_remove", map[string]string{"uid": uid})
	return err
}

func (c *Client) PlayedList(uid string) ([]Episode, error) {
	var list []Episode
	err := c.Call("/played_list", map[string]string{"uid": uid}, &list)
	return list, err
}

func (c *Client) PlayedHistoryUpdate(eid string) error {
	_, err := c.Raw("/episode_played_history_list_update", map[string]string{"eid": eid})
	return err
}

func (c *Client) Mileage() (Mileage, error) {
	var m Mileage
	err := c.Call("/mileage_get", map[string]any{}, &m)
	return m, err
}

func (c *Client) MileageList(all bool) (json.RawMessage, error) {
	return c.Raw("/mileage_list", map[string]any{"all": all})
}

type Tracking struct {
	EID            string `json:"eid"`
	PID            string `json:"pid"`
	StartTimestamp int64  `json:"startTimestamp"`
	EndTimestamp   int64  `json:"endTimestamp"`
	IsSpeaker      bool   `json:"isSpeaker"`
	IsOffline      bool   `json:"isOffline"`
	IsTrial        bool   `json:"isTrial"`
	WithSpeed      bool   `json:"withSpeed"`
}

func (c *Client) MileageUpdate(tracking []Tracking) error {
	_, err := c.Raw("/mileage_update", map[string]any{"tracking": tracking})
	return err
}

func (c *Client) PickRecent(uid string, loadMoreKey any) (List, error) {
	payload := map[string]any{"uid": uid}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("pick_list_recent", payload, &list)
	return list, err
}

func (c *Client) EditorPickHistory(loadMoreKey any) (List, error) {
	payload := map[string]any{}
	if loadMoreKey != nil {
		payload["loadMoreKey"] = loadMoreKey
	}
	var list List
	err := c.Call("editor_pick_list_history", payload, &list)
	return list, err
}

func (c *Client) Sticker(uid string, skip int) (List, error) {
	var list List
	err := c.Call("/sticker", map[string]any{"uid": uid, "loadMoreKey": map[string]int{"skip": skip}}, &list)
	return list, err
}

func (c *Client) PrivateMedia(eid string) (string, error) {
	var data struct {
		URL string `json:"url"`
	}
	err := c.Call("private_media_get", map[string]string{"eid": eid}, &data)
	return data.URL, err
}

// PlayableURL resolves the audio URL of an episode, including paid and trial
// episodes, matching the original player's branching logic.
func (c *Client) PlayableURL(ep Episode) (string, bool, error) {
	if ep.PayType == "PAY_EPISODE" {
		if ep.IsOwned {
			url, err := c.PrivateMedia(ep.EID)
			return url, false, err
		}
		if ep.Trial != nil && ep.Trial.Segment != "" {
			return ep.Trial.Segment, true, nil
		}
		return "", false, fmt.Errorf("该单集需要购买后收听")
	}
	return ep.Media.Source.URL, false, nil
}
