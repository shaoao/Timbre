package app

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/shaoao/timbre/bridge"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/player"
	"github.com/spf13/viper"
)

type Route string

const (
	RouteLogin        Route = "login"
	RouteHome         Route = "home"
	RouteSearch       Route = "search"
	RouteSubscription Route = "subscription"
	RouteFavorites    Route = "favorites"
	RouteProfile      Route = "profile"
	RouteSetting      Route = "setting"
	RouteAbout        Route = "about"
	RoutePodcast      Route = "podcast"
	RoutePicks        Route = "picks"
)

type routeEntry struct {
	route Route
	pid   string
	uid   string
}

type homeData struct {
	Popular     []api.Episode
	EditorPicks []api.Episode
	Recommended []api.Podcast
	Likes       []api.Pick
	NewPodcasts []api.Episode
	Loading     bool
}

type searchData struct {
	Podcasts []api.Podcast
	Episodes []api.Episode
	Users    []api.User
	Loading  bool
}

// ModalKind enumerates the global dialogs rendered over every page.
type ModalKind string

const (
	ModalNone      ModalKind = ""
	ModalProfile   ModalKind = "profile"
	ModalPodcast   ModalKind = "podcast"
	ModalSticker   ModalKind = "sticker"
	ModalComment   ModalKind = "comment"
	ModalEpisode   ModalKind = "episode"
	ModalUpgrade   ModalKind = "upgrade"
	ModalProxy     ModalKind = "proxy"
	ModalBlocked   ModalKind = "blocked"
	ModalChangelog ModalKind = "changelog"
	ModalBulletin  ModalKind = "bulletin"
	ModalMileage   ModalKind = "mileage"
	ModalFollow    ModalKind = "follow"
	ModalConfirm   ModalKind = "confirm"
)

// State is the application's view model. It is read every frame by the
// immediate-mode views and written by background loads under mu.
type State struct {
	mu sync.RWMutex

	ctx     *ui.Context
	client  *api.Client
	backend *bridge.App
	player  *player.Player

	route   Route
	history []routeEntry
	at      int
	pid     string
	uid     string

	user        api.User
	stats       api.UserStats
	preference  api.Preference
	loggedIn    bool
	booting     bool
	message     string
	themeMode   string
	speakerMode bool
	offlineMode bool

	home      homeData
	search    searchData
	keyword   string
	searchTab int

	subscriptions []api.Podcast
	favEpisodes   []api.Episode
	favComments   []api.Comment
	favTab        int
	podcast       api.Podcast
	podcastEps    []api.Episode
	related       []api.Podcast
	bulletin      json.RawMessage
	honors        json.RawMessage
	podcastTab    int
	podcastKey    string
	episodeKey    string

	played    []api.Episode
	mileage   api.Mileage
	stickers  []api.Sticker
	picks     []api.Episode
	blocked   []api.User
	followers []api.User

	comments    []api.Comment
	commentEID  string
	replyTo     string
	liveCount   string
	commentSort int
	currentEp   api.Episode

	modal        ModalKind
	modalUID     string
	modalPID     string
	modalEID     string
	modalText    string
	confirmTitle string
	confirmBody  string
	confirmYes   func()
	modalData    json.RawMessage

	playerExpanded bool
	playlistOpen   bool
	volumeBefore   float64
	speedOptions   []float64
	speedOpen      bool

	loginTab      int
	phone         string
	code          string
	qrURL         string
	qrID          string
	qrStatus      string
	qrCreating    bool
	qrPollErrors  int
	sendCountdown int
	lastSend      time.Time

	proxyEnabled bool
	proxyIP      string
	proxyPort    string

	upgradeInfo *bridge.CheckUpgradeInfo
	changelog   string
	progress    float32
	reportTicks int
	lastReport  time.Time
}

func NewState(client *api.Client, backend *bridge.App, p *player.Player) *State {
	s := &State{
		client: client, backend: backend, player: p,
		route: RouteHome, themeMode: viper.GetString("setting.theme"),
		proxyEnabled: viper.GetBool("proxy.enabled"),
		proxyIP:      viper.GetString("proxy.ip"), proxyPort: viper.GetString("proxy.port"),
		booting: true, volumeBefore: 0.8,
	}
	if s.themeMode == "" {
		s.themeMode = "system"
	}
	if err := viper.WriteConfig(); err != nil {
		log.Printf("保存配置失败: %v", err)
	}
	p.OnChange = func() { s.invalidate() }
	p.OnEnded = func(item player.Item) { s.onEpisodeEnded(item) }
	bridge.EventHandler = s.handleBackendEvent
	return s
}

func (s *State) SetContext(c *ui.Context) {
	s.mu.Lock()
	s.ctx = c
	s.mu.Unlock()
}

func (s *State) invalidate() {
	s.mu.RLock()
	c := s.ctx
	s.mu.RUnlock()
	if c != nil {
		c.Invalidate()
	}
}

func (s *State) goDo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("后台任务异常: %v", r)
			}
			s.invalidate()
		}()
		fn()
	}()
}

func (s *State) Say(text string) {
	s.mu.Lock()
	s.message = text
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) Message() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.message
}

// Bootstrap restores the session and loads the first page.
func (s *State) Bootstrap() {
	s.goDo(func() {
		if !api.HasLogin() {
			s.setRoute(RouteLogin)
			s.setBooting(false)
			return
		}
		user, err := s.client.Profile()
		if err != nil {
			// A 401 does not mean the session is gone: rotate the token once
			// before dropping back to the login screen.
			if refreshErr := s.client.Refresh(); refreshErr == nil {
				user, err = s.client.Profile()
			}
		}
		if err != nil {
			// Keep the testing session alive with cached profile data instead
			// of forcing a new SMS login on every restart.
			if cached, ok := api.CachedProfile(); ok {
				s.mu.Lock()
				s.user, s.loggedIn = cached, true
				s.mu.Unlock()
				s.LoadHome()
				s.restoreLastPlay()
				s.setBooting(false)
				s.setRoute(RouteHome)
				s.Say("网络暂不可用，已使用本地资料继续")
				return
			}
			s.Say("登录状态已失效，请重新登录：" + err.Error())
			s.setRoute(RouteLogin)
			s.setBooting(false)
			return
		}
		_ = api.CacheProfile(user)
		s.mu.Lock()
		s.user = user
		s.loggedIn = true
		s.mu.Unlock()
		go func() { _ = s.refreshStats(user.UID) }()
		go func() { _ = s.refreshPreference() }()
		s.LoadHome()
		s.restoreLastPlay()
		s.setBooting(false)
		s.setRoute(RouteHome)
	})
}

func (s *State) setBooting(v bool) {
	s.mu.Lock()
	s.booting = v
	s.mu.Unlock()
}

func (s *State) IsBooting() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.booting
}

func (s *State) setRoute(r Route) {
	s.mu.Lock()
	s.route = r
	if r != RoutePodcast {
		s.pid = ""
	}
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) Navigate(r Route, pid, uid string) {
	s.mu.Lock()
	if r == RoutePodcast {
		s.pid = pid
	}
	if uid != "" {
		s.uid = uid
	}
	if len(s.history) == 0 || s.history[0].route != r || s.history[0].pid != pid {
		s.history = append([]routeEntry{{route: r, pid: pid, uid: uid}}, s.history...)
		if len(s.history) > 40 {
			s.history = s.history[:40]
		}
		s.at = 0
	}
	s.route = r
	s.mu.Unlock()
	s.invalidate()
	s.loadRoute(r, pid, uid)
}

func (s *State) Back() {
	s.mu.Lock()
	if s.at >= len(s.history)-1 {
		s.mu.Unlock()
		return
	}
	s.at++
	entry := s.history[s.at]
	s.route, s.pid, s.uid = entry.route, entry.pid, entry.uid
	s.mu.Unlock()
	s.invalidate()
	s.loadRoute(entry.route, entry.pid, entry.uid)
}

func (s *State) Forward() {
	s.mu.Lock()
	if s.at <= 0 {
		s.mu.Unlock()
		return
	}
	s.at--
	entry := s.history[s.at]
	s.route, s.pid, s.uid = entry.route, entry.pid, entry.uid
	s.mu.Unlock()
	s.invalidate()
	s.loadRoute(entry.route, entry.pid, entry.uid)
}

func (s *State) CanBack() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.at < len(s.history)-1
}
func (s *State) CanForward() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.at > 0
}

func (s *State) Route() Route {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.route
}
func (s *State) PID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pid
}
func (s *State) CurrentUser() api.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.user
}
func (s *State) LoggedIn() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loggedIn
}
func (s *State) ThemeMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.themeMode
}

func (s *State) loadRoute(r Route, pid, uid string) {
	switch r {
	case RouteHome:
		s.LoadHome()
	case RouteSubscription:
		s.LoadSubscriptions()
	case RouteFavorites:
		s.LoadFavorites()
	case RouteProfile:
		if uid != "" {
			s.LoadProfile(uid)
		} else {
			s.LoadStats()
		}
	case RoutePodcast:
		if pid != "" {
			s.LoadPodcast(pid)
		}
	case RoutePicks:
		s.LoadPicks()
	case RouteSetting:
		s.LoadSettings()
	}
}

func (s *State) handleBackendEvent(name string, args ...any) {
	switch name {
	case "ShowProfileModal":
		if o, ok := args[0].(bridge.ShowProfileModalOptions); ok {
			s.OpenProfile(o.Uid)
		}
	case "ShowPodcastDetailModal":
		if o, ok := args[0].(bridge.ShowPodcastDetailModalOptions); ok {
			s.OpenPodcast(o.Pid)
		}
	case "ShowSubscriptionModal":
		if o, ok := args[0].(bridge.ShowSubscriptionModalOptions); ok {
			s.OpenProfile(o.Uid)
		}
	case "ShowStickerModal":
		if o, ok := args[0].(bridge.ShowStickerModalOptions); ok {
			s.OpenStickers(o.Uid)
		}
	case "download-progress":
		if len(args) > 0 {
			if p, ok := args[0].(float64); ok {
				s.mu.Lock()
				s.progress = float32(p)
				s.mu.Unlock()
				s.invalidate()
			}
		}
	case "download-error", "download-complete":
		s.Say(fmt.Sprint(args...))
	}
}

// LoadHome fetches every discovery section, as the original home page does.
func (s *State) LoadHome() {
	s.mu.Lock()
	s.home.Loading = true
	s.mu.Unlock()
	s.invalidate()

	s.goDo(func() {
		items, err := s.client.Discovery("")
		if err != nil {
			s.Say("加载首页失败：" + err.Error())
			s.mu.Lock()
			s.home.Loading = false
			s.mu.Unlock()
			return
		}
		var popular, editor []api.Episode
		for _, item := range items {
			switch item.Type {
			case "DISCOVERY_EPISODE_RECOMMEND":
				var d struct {
					Target []struct {
						Episode api.Episode `json:"episode"`
					} `json:"target"`
				}
				_ = json.Unmarshal(item.Data, &d)
				for _, t := range d.Target {
					popular = append(popular, t.Episode)
				}
			case "EDITOR_PICK":
				var d struct {
					Picks []struct {
						Episode api.Episode `json:"episode"`
					} `json:"picks"`
				}
				_ = json.Unmarshal(item.Data, &d)
				for _, t := range d.Picks {
					editor = append(editor, t.Episode)
				}
			}
		}

		more, err := s.client.Discovery("pick")
		var likes []api.Pick
		var fresh []api.Episode
		if err == nil {
			for _, item := range more {
				switch item.Type {
				case "DISCOVERY_PICK":
					var d []struct {
						Pick api.Pick `json:"pick"`
					}
					_ = json.Unmarshal(item.Data, &d)
					for _, p := range d {
						likes = append(likes, p.Pick)
					}
				case "PILOT":
					var d struct {
						Target []struct {
							Episode api.Episode `json:"episode"`
						} `json:"target"`
					}
					_ = json.Unmarshal(item.Data, &d)
					for _, t := range d.Target {
						fresh = append(fresh, t.Episode)
					}
				}
			}
		}

		var recommended []api.Podcast
		if topics, err := s.client.Discovery("discoveryTopic"); err == nil {
			for _, item := range topics {
				var d []struct {
					DisplayType string `json:"displayType"`
					Target      []struct {
						Podcast api.Podcast `json:"podcast"`
					} `json:"target"`
				}
				_ = json.Unmarshal(item.Data, &d)
				for _, block := range d {
					if block.DisplayType != "PODCAST_DEFAULT" {
						continue
					}
					for _, t := range block.Target {
						recommended = append(recommended, t.Podcast)
					}
				}
			}
		}

		s.mu.Lock()
		s.home = homeData{Popular: popular, EditorPicks: editor, Recommended: recommended, Likes: likes, NewPodcasts: fresh}
		s.mu.Unlock()
	})
}

func (s *State) RefreshPopular() {
	s.goDo(func() {
		raw, err := s.client.RefreshEpisodeRecommend()
		if err != nil {
			s.Say("换一换失败：" + err.Error())
			return
		}
		var d struct {
			Target []struct {
				Episode api.Episode `json:"episode"`
			} `json:"target"`
		}
		_ = json.Unmarshal(raw, &d)
		var list []api.Episode
		for _, t := range d.Target {
			list = append(list, t.Episode)
		}
		s.mu.Lock()
		s.home.Popular = list
		s.mu.Unlock()
	})
}

func (s *State) Home() homeData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.home
}

func (s *State) LoadSubscriptions() {
	s.goDo(func() {
		list, err := s.client.Subscription("", nil)
		if err != nil {
			s.Say("加载订阅失败：" + err.Error())
			return
		}
		var podcasts []api.Podcast
		_ = json.Unmarshal(list.Data, &podcasts)
		s.mu.Lock()
		s.subscriptions = podcasts
		s.mu.Unlock()
	})
}

func (s *State) Subscriptions() []api.Podcast {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Podcast(nil), s.subscriptions...)
}

func (s *State) LoadFavorites() {
	s.goDo(func() {
		eps, err := s.client.FavoriteEpisodeList()
		if err != nil {
			s.Say("加载收藏失败：" + err.Error())
		}
		comments, err := s.client.CommentCollectList(nil)
		if err != nil {
			s.Say("加载收藏评论失败：" + err.Error())
		}
		var cs []api.Comment
		_ = json.Unmarshal(comments.Data, &cs)
		s.mu.Lock()
		if eps != nil {
			s.favEpisodes = eps
		}
		if cs != nil {
			s.favComments = cs
		}
		s.mu.Unlock()
	})
}

func (s *State) Favorites() ([]api.Episode, []api.Comment, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Episode(nil), s.favEpisodes...), append([]api.Comment(nil), s.favComments...), s.favTab
}

func (s *State) SetFavTab(tab int) {
	s.mu.Lock()
	s.favTab = tab
	s.mu.Unlock()
}

func (s *State) LoadPodcast(pid string) {
	s.mu.Lock()
	s.podcastKey = pid
	s.podcastEps = nil
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		pod, err := s.client.PodcastDetail(pid)
		if err != nil {
			s.Say("加载节目失败：" + err.Error())
			return
		}
		eps, err := s.client.EpisodeList(pid, "DESC", nil)
		var episodes []api.Episode
		if err == nil {
			_ = json.Unmarshal(eps.Data, &episodes)
		}
		related, _ := s.client.PodcastRelated(pid)
		bulletin, _ := s.client.PodcastBulletin(pid)
		honors, _ := s.client.PodcastHonors(pid)
		s.mu.Lock()
		s.podcast = pod
		s.podcastEps = episodes
		s.related = related
		s.bulletin = bulletin
		s.honors = honors
		s.mu.Unlock()
	})
}

func (s *State) PodcastView() (api.Podcast, []api.Episode, []api.Podcast, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.podcast, append([]api.Episode(nil), s.podcastEps...), append([]api.Podcast(nil), s.related...), s.podcastTab
}

func (s *State) SetPodcastTab(tab int) {
	s.mu.Lock()
	s.podcastTab = tab
	s.mu.Unlock()
}

func (s *State) LoadProfile(uid string) {
	s.goDo(func() {
		user, err := s.client.GetProfile(uid)
		if err == nil {
			s.mu.Lock()
			s.user = user
			s.mu.Unlock()
		}
		s.refreshStats(uid)
		s.LoadPlayed(uid)
		s.LoadStickers(uid)
	})
}

func (s *State) refreshStats(uid string) error {
	stats, err := s.client.UserStats(uid)
	if err == nil {
		s.mu.Lock()
		s.stats = stats
		s.mu.Unlock()
	}
	return err
}

func (s *State) LoadStats() { s.goDo(func() { _ = s.refreshStats(s.CurrentUser().UID) }) }

func (s *State) Stats() api.UserStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats
}

func (s *State) refreshPreference() error {
	pref, err := s.client.PreferenceGet()
	if err == nil {
		s.mu.Lock()
		s.preference = pref
		s.mu.Unlock()
	}
	return err
}

func (s *State) Preference() api.Preference {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.preference
}

func (s *State) UpdatePreference(key string, value bool) {
	s.goDo(func() {
		if err := s.client.PreferenceUpdate(key, value); err != nil {
			s.Say("更新偏好失败：" + err.Error())
			return
		}
		_ = s.refreshPreference()
	})
}

func (s *State) LoadPlayed(uid string) {
	s.goDo(func() {
		list, err := s.client.PlayedList(uid)
		if err == nil {
			s.mu.Lock()
			s.played = list
			s.mu.Unlock()
		}
	})
}

func (s *State) Played() []api.Episode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Episode(nil), s.played...)
}

func (s *State) LoadStickers(uid string) {
	s.goDo(func() {
		list, err := s.client.Sticker(uid, 0)
		if err == nil {
			var stickers []api.Sticker
			_ = json.Unmarshal(list.Data, &stickers)
			s.mu.Lock()
			s.stickers = stickers
			s.mu.Unlock()
		}
	})
}

func (s *State) Stickers() []api.Sticker {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Sticker(nil), s.stickers...)
}

func (s *State) LoadPicks() {
	s.goDo(func() {
		list, err := s.client.EditorPickHistory(nil)
		if err != nil {
			s.Say("加载精选历史失败：" + err.Error())
			return
		}
		var days []struct {
			Date  string `json:"date"`
			Picks []struct {
				Episode api.Episode `json:"episode"`
			} `json:"picks"`
		}
		_ = json.Unmarshal(list.Data, &days)
		var eps []api.Episode
		for _, d := range days {
			for _, p := range d.Picks {
				eps = append(eps, p.Episode)
			}
		}
		s.mu.Lock()
		s.picks = eps
		s.mu.Unlock()
	})
}

func (s *State) Picks() []api.Episode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Episode(nil), s.picks...)
}

func (s *State) Search(keyword string) {
	s.mu.Lock()
	s.keyword = keyword
	s.search.Loading = true
	s.mu.Unlock()
	s.invalidate()
	if strings.TrimSpace(keyword) == "" {
		return
	}
	s.goDo(func() {
		var podcasts []api.Podcast
		var episodes []api.Episode
		var users []api.User
		for _, typ := range []string{"PODCAST", "EPISODE", "USER"} {
			list, err := s.client.Search(keyword, typ, nil)
			if err != nil {
				continue
			}
			switch typ {
			case "PODCAST":
				_ = json.Unmarshal(list.Data, &podcasts)
			case "EPISODE":
				_ = json.Unmarshal(list.Data, &episodes)
			case "USER":
				_ = json.Unmarshal(list.Data, &users)
			}
		}
		s.mu.Lock()
		s.search = searchData{Podcasts: podcasts, Episodes: episodes, Users: users}
		s.mu.Unlock()
	})
}

func (s *State) SearchView() (searchData, string, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.search, s.keyword, s.searchTab
}

func (s *State) SetSearchTab(tab int) {
	s.mu.Lock()
	s.searchTab = tab
	s.mu.Unlock()
}

func (s *State) Keyword() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.keyword
}
func (s *State) SetKeyword(v string) {
	s.mu.Lock()
	s.keyword = v
	s.mu.Unlock()
}

// PlayEpisode resolves the media URL and starts playback.
func (s *State) PlayEpisode(ep api.Episode, autoplay bool, startAt float64) {
	s.goDo(func() {
		url, trial, err := s.client.PlayableURL(ep)
		if err != nil {
			s.Say(err.Error())
			return
		}
		if trial {
			s.Say("正在播放试听内容")
		}
		cover := ep.Image.PicURL
		if cover == "" {
			cover = ep.Podcast.Image.PicURL
		}
		item := player.Item{
			URL: url, EID: ep.EID, PID: ep.PID, Title: ep.Title,
			Cover: cover, Podcast: ep.Podcast.Title, Duration: float64(ep.Duration), IsTrial: trial,
		}
		s.mu.Lock()
		s.currentEp = ep
		s.mu.Unlock()
		s.player.AddToPlaylist(item)
		if err := s.player.Load(item, startAt); err != nil {
			s.Say("播放失败：" + err.Error())
			return
		}
		if autoplay {
			s.player.Play()
		}
		viper.Set("play.last_play_eid", ep.EID)
		_ = viper.WriteConfig()
		_ = s.client.PlayedHistoryUpdate(ep.EID)
		s.lastReport = time.Now()
	})
}

func (s *State) AddToPlaylist(ep api.Episode) {
	s.goDo(func() {
		cover := ep.Image.PicURL
		if cover == "" {
			cover = ep.Podcast.Image.PicURL
		}
		count := s.player.AddToPlaylist(player.Item{
			URL: ep.Media.Source.URL, EID: ep.EID, PID: ep.PID,
			Title: ep.Title, Cover: cover, Podcast: ep.Podcast.Title,
			Duration: float64(ep.Duration),
		})
		if count > 0 {
			s.Say("已添加到播放列表")
		} else {
			s.Say("已在播放列表中")
		}
	})
}

func (s *State) restoreLastPlay() {
	eid := viper.GetString("play.last_play_eid")
	if eid == "" {
		return
	}
	ep, err := s.client.EpisodeDetail(eid)
	if err != nil {
		return
	}
	progress, err := s.client.EpisodeProgress([]string{eid})
	if err == nil && len(progress) > 0 {
		s.PlayEpisode(ep, false, progress[0].Progress)
	} else {
		s.PlayEpisode(ep, false, 0)
	}
}

func (s *State) onEpisodeEnded(item player.Item) {
	_ = s.client.EpisodeProgressUpdate(item.EID, item.PID, item.Duration)
	s.goDo(func() {
		s.reportMileage(item, item.Duration, item.Duration)
	})
}

// ReportPlayback mirrors the original 60s progress and mileage reports.
func (s *State) ReportPlayback() {
	s.mu.Lock()
	s.reportTicks++
	current := s.player.Current()
	should := s.reportTicks%120 == 0 && current.EID != "" && s.player.IsPlaying()
	s.mu.Unlock()
	if !should {
		return
	}
	s.goDo(func() {
		pos := s.player.Position()
		_ = s.client.EpisodeProgressUpdate(current.EID, current.PID, pos)
		s.reportMileage(current, pos-60, pos)
	})
}

func (s *State) reportMileage(item player.Item, from, to float64) {
	if from < 0 {
		from = 0
	}
	now := time.Now().UnixMilli()
	start := now - int64((to-from)*1000)
	_ = s.client.MileageUpdate([]api.Tracking{{
		EID: item.EID, PID: item.PID,
		StartTimestamp: start, EndTimestamp: now,
		IsSpeaker: s.speakerMode, IsOffline: s.offlineMode,
		IsTrial: item.IsTrial, WithSpeed: s.player.Rate() != 1,
	}})
}

func (s *State) ToggleFavorite(ep api.Episode) {
	s.goDo(func() {
		if err := s.client.FavoriteEpisodeUpdate(ep.EID, !ep.IsFavorited); err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.Say("已更新收藏")
		s.LoadFavorites()
	})
}

func (s *State) ToggleSubscribe(pod api.Podcast) {
	s.goDo(func() {
		mode := "ON"
		if strings.Contains(pod.SubscriptionStatus, "SUBSCRIBED") {
			mode = "OFF"
		}
		if err := s.client.SubscriptionUpdate(pod.PID, mode); err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.Say("已更新订阅")
		s.LoadPodcast(pod.PID)
		s.LoadSubscriptions()
	})
}

func (s *State) LoadFollow(kind, uid string) {
	s.goDo(func() {
		var users []api.User
		var err error
		if kind == "following" {
			users, err = s.client.FollowingList(uid)
		} else {
			users, err = s.client.FollowerList(uid)
		}
		if err != nil {
			s.Say("加载列表失败：" + err.Error())
			return
		}
		s.mu.Lock()
		s.followers = users
		s.modal = ModalFollow
		s.mu.Unlock()
	})
}

func (s *State) LoadLiveCount(eid string) {
	s.goDo(func() {
		raw, err := s.client.LiveCount(eid)
		if err != nil {
			return
		}
		var d struct {
			AudiencesCountText string `json:"audiencesCountText"`
		}
		_ = json.Unmarshal(raw, &d)
		s.mu.Lock()
		s.liveCount = d.AudiencesCountText
		s.mu.Unlock()
	})
}

func (s *State) LiveCount() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.liveCount
}

func (s *State) ReplyTo() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.replyTo
}

func (s *State) SetReplyTo(id string) {
	s.mu.Lock()
	s.replyTo = id
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) LoadComments(eid string) {
	s.mu.Lock()
	s.commentEID = eid
	s.comments = nil
	s.mu.Unlock()
	s.goDo(func() {
		order := "HOT"
		s.mu.RLock()
		if s.commentSort == 1 {
			order = "TIME"
		}
		s.mu.RUnlock()
		list, err := s.client.CommentPrimary(order, eid, "EPISODE", nil)
		if err != nil {
			s.Say("加载评论失败：" + err.Error())
			return
		}
		var comments []api.Comment
		_ = json.Unmarshal(list.Data, &comments)
		s.mu.Lock()
		s.comments = comments
		s.mu.Unlock()
	})
}

func (s *State) CurrentEpisode() api.Episode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentEp
}

func (s *State) Comments() []api.Comment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Comment(nil), s.comments...)
}

func (s *State) SetCommentSort(v int) {
	s.mu.Lock()
	s.commentSort = v
	s.mu.Unlock()
	if eid := s.player.Current().EID; eid != "" {
		s.LoadComments(eid)
	}
}

func (s *State) CreateComment(text, replyTo string) {
	eid := s.player.Current().EID
	if eid == "" {
		return
	}
	s.goDo(func() {
		if _, err := s.client.CommentCreate(text, eid, "EPISODE", replyTo); err != nil {
			s.Say("发表评论失败：" + err.Error())
			return
		}
		s.Say("评论已发表")
		s.LoadComments(eid)
	})
}

func (s *State) LikeComment(c api.Comment) {
	s.goDo(func() {
		if err := s.client.CommentLikeUpdate(c.ID, !c.Liked); err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.LoadComments(s.player.Current().EID)
	})
}

func (s *State) LoadSettings() {
	s.goDo(func() {
		info := s.backend.CheckForUpgrade()
		blocked, err := s.client.BlockedList()
		if err == nil {
			s.mu.Lock()
			s.blocked = blocked
			s.mu.Unlock()
		}
		if info != nil {
			s.mu.Lock()
			s.upgradeInfo = info
			s.mu.Unlock()
		}
	})
}

func (s *State) Blocked() []api.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.User(nil), s.blocked...)
}

func (s *State) UpgradeInfo() *bridge.CheckUpgradeInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.upgradeInfo
}

func (s *State) SetTheme(mode string) {
	s.mu.Lock()
	s.themeMode = mode
	s.mu.Unlock()
	viper.Set("setting.theme", mode)
	_ = viper.WriteConfig()
	s.backend.SetMacAppearance(mode)
	s.invalidate()
}

func (s *State) SetExperimental(speaker, offline bool) {
	s.mu.Lock()
	s.speakerMode, s.offlineMode = speaker, offline
	s.mu.Unlock()
}

func (s *State) Experimental() (bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.speakerMode, s.offlineMode
}

func (s *State) SetProxy(enabled bool, ip, port string) {
	s.mu.Lock()
	s.proxyEnabled, s.proxyIP, s.proxyPort = enabled, ip, port
	s.mu.Unlock()
	viper.Set("proxy.enabled", enabled)
	viper.Set("proxy.ip", ip)
	viper.Set("proxy.port", port)
	_ = viper.WriteConfig()
}

func (s *State) Proxy() (bool, string, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.proxyEnabled, s.proxyIP, s.proxyPort
}

func (s *State) Logout() {
	s.goDo(func() {
		_ = api.Logout()
		s.player.Stop()
		s.player.ClearPlaylist()
		s.mu.Lock()
		s.loggedIn = false
		s.user = api.User{}
		s.qrURL, s.qrID, s.qrStatus, s.qrPollErrors = "", "", "", 0
		s.mu.Unlock()
		s.setRoute(RouteLogin)
		s.Say("已退出登录")
	})
}

func (s *State) SendCode() {
	phone := normalizePhone(s.Phone())
	if !validPhone(phone) {
		s.Say("请输入正确的手机号")
		return
	}
	s.goDo(func() {
		if err := s.client.SendCode(phone, ""); err != nil {
			s.Say("验证码发送失败：" + err.Error())
			return
		}
		s.mu.Lock()
		s.sendCountdown = 60
		s.lastSend = time.Now()
		s.mu.Unlock()
		go func() {
			for i := 0; i < 60; i++ {
				time.Sleep(time.Second)
				s.mu.Lock()
				if s.sendCountdown > 0 {
					s.sendCountdown--
				}
				s.mu.Unlock()
				s.invalidate()
			}
		}()
		s.Say("验证码已发送")
	})
}

func normalizePhone(v string) string {
	v = strings.TrimSpace(v)
	v = strings.ReplaceAll(v, " ", "")
	return strings.ReplaceAll(v, "-", "")
}

func validPhone(v string) bool {
	v = strings.TrimSpace(v)
	if len(v) < 6 || len(v) > 20 {
		return false
	}
	for _, r := range v {
		if !(r >= '0' && r <= '9') && r != '+' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}

func (s *State) Countdown() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sendCountdown
}

func (s *State) LoginWithCode() {
	phone, code := normalizePhone(s.Phone()), s.Code()
	if !validPhone(phone) {
		s.Say("请输入正确的手机号")
		return
	}
	if strings.TrimSpace(code) == "" {
		s.Say("请输入验证码")
		return
	}
	s.goDo(func() {
		user, err := s.client.LoginWithCode(phone, code, "")
		if err != nil {
			s.Say("登录失败：" + err.Error())
			return
		}
		_ = api.CacheProfile(user)
		s.mu.Lock()
		s.user = user
		s.loggedIn = true
		s.mu.Unlock()
		s.Say(fmt.Sprintf("欢迎，%s", user.Nickname))
		s.LoadHome()
		s.setRoute(RouteHome)
	})
}

func (s *State) StartQRLogin() {
	s.mu.Lock()
	if s.qrCreating || s.qrURL != "" && (s.qrStatus == "WAITING" || s.qrStatus == "SCANNED") {
		s.mu.Unlock()
		return
	}
	s.qrCreating = true
	s.qrURL, s.qrID, s.qrStatus = "", "", "CREATING"
	s.mu.Unlock()
	s.invalidate()

	s.goDo(func() {
		defer func() {
			s.mu.Lock()
			s.qrCreating = false
			s.mu.Unlock()
		}()
		url, id, err := s.client.QRCodeCreate()
		if err != nil || url == "" {
			s.mu.Lock()
			s.qrURL, s.qrID, s.qrStatus, s.qrPollErrors = "", "", "FAILED", 0
			s.mu.Unlock()
			s.invalidate()
			if err != nil {
				s.Say("创建二维码失败：" + err.Error())
			} else {
				s.Say("创建二维码失败：服务返回为空")
			}
			return
		}
		s.mu.Lock()
		s.qrURL, s.qrID, s.qrStatus, s.qrPollErrors = url, id, "WAITING", 0
		s.mu.Unlock()
		s.invalidate()

		go func() {
			for i := 0; i < 120; i++ {
				time.Sleep(time.Second)
				s.mu.RLock()
				currentID, login := s.qrID, s.loggedIn
				s.mu.RUnlock()
				if currentID != id || login {
					return
				}
				status, access, refresh, err := s.client.QRCodeLogin(id)
				if err != nil {
					s.mu.Lock()
					s.qrPollErrors++
					failed := s.qrPollErrors >= 5
					if failed {
						s.qrStatus = "FAILED"
					}
					s.mu.Unlock()
					if failed {
						s.invalidate()
						s.Say("二维码状态查询失败：" + err.Error())
						return
					}
					continue
				}
				status = normalizeQRStatus(status)
				s.mu.Lock()
				changed := s.qrStatus != status
				s.qrStatus = status
				s.qrPollErrors = 0
				s.mu.Unlock()
				if changed {
					s.invalidate()
				}
				if err == nil && access != "" {
					if err := api.SetTokens(access, refresh); err != nil {
						s.Say("保存登录信息失败：" + err.Error())
						return
					}
					user, err := s.client.Profile()
					if err != nil {
						if cached, ok := api.CachedProfile(); ok {
							user = cached
						}
					}
					if user.UID != "" {
						_ = api.CacheProfile(user)
						s.mu.Lock()
						s.user, s.loggedIn = user, true
						s.mu.Unlock()
						s.setRoute(RouteHome)
						s.LoadHome()
					}
					return
				}
				if status == "EXPIRED" || status == "USED" {
					// Refresh silently: no button for the user to press.
					s.StartQRLogin()
					return
				}
			}
		}()
	})
}

// normalizeQRStatus folds the upstream spelling "WAITTING" into WAITING.
func normalizeQRStatus(v string) string {
	switch v {
	case "WAITTING", "WAITING":
		return "WAITING"
	case "CONFIRMED":
		return "USED"
	default:
		return v
	}
}

func (s *State) QRCode() (string, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.qrURL, s.qrStatus
}

func (s *State) LoginTab() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loginTab
}
func (s *State) SetLoginTab(v int) {
	s.mu.Lock()
	changed := s.loginTab != v
	s.loginTab = v
	s.mu.Unlock()
	s.invalidate()
	if changed && v == 1 {
		// Entering the QR page creates the code immediately.
		s.StartQRLogin()
	}
}

func (s *State) Phone() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.phone
}
func (s *State) SetPhone(v string) {
	s.mu.Lock()
	s.phone = v
	s.mu.Unlock()
}
func (s *State) Code() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.code
}
func (s *State) SetCode(v string) {
	s.mu.Lock()
	s.code = v
	s.mu.Unlock()
}
func (s *State) OpenProfile(uid string) {
	s.mu.Lock()
	s.modal, s.modalUID = ModalProfile, uid
	s.mu.Unlock()
	s.LoadProfile(uid)
}
func (s *State) OpenPodcast(pid string) {
	s.mu.Lock()
	s.modal, s.modalPID = ModalPodcast, pid
	s.mu.Unlock()
	s.LoadPodcast(pid)
}
func (s *State) OpenStickers(uid string) {
	s.mu.Lock()
	s.modal, s.modalUID = ModalSticker, uid
	s.mu.Unlock()
	s.LoadStickers(uid)
}
func (s *State) OpenComments(eid string) {
	s.mu.Lock()
	s.modal, s.modalEID = ModalComment, eid
	s.mu.Unlock()
	s.LoadComments(eid)
}
func (s *State) OpenEpisode(eid string) {
	s.mu.Lock()
	s.modal, s.modalEID = ModalEpisode, eid
	s.mu.Unlock()
	s.goDo(func() {
		ep, err := s.client.EpisodeDetail(eid)
		if err != nil {
			s.Say("加载单集详情失败：" + err.Error())
			return
		}
		b, _ := json.Marshal(ep)
		s.mu.Lock()
		s.modalData = b
		s.mu.Unlock()
	})
}
func (s *State) OpenChangelog() {
	s.goDo(func() {
		info := s.backend.ShowChangelog()
		s.mu.Lock()
		if info.Flag {
			s.changelog = info.Info
		} else {
			s.changelog = "获取更新日志失败：" + info.Err
		}
		s.modal = ModalChangelog
		s.mu.Unlock()
	})
}
func (s *State) OpenUpgrade() {
	s.mu.Lock()
	s.modal = ModalUpgrade
	s.mu.Unlock()
}
func (s *State) OpenProxy() {
	s.mu.Lock()
	s.modal = ModalProxy
	s.mu.Unlock()
}
func (s *State) OpenBlocked() {
	s.mu.Lock()
	s.modal = ModalBlocked
	s.mu.Unlock()
	s.LoadSettings()
}
func (s *State) OpenMileage() {
	s.mu.Lock()
	s.modal = ModalMileage
	s.mu.Unlock()
	s.goDo(func() {
		m, err := s.client.Mileage()
		if err == nil {
			s.mu.Lock()
			s.mileage = m
			s.mu.Unlock()
		}
	})
}

func (s *State) AskConfirm(title, body string, yes func()) {
	s.mu.Lock()
	s.modal = ModalConfirm
	s.confirmTitle, s.confirmBody, s.confirmYes = title, body, yes
	s.mu.Unlock()
}

func (s *State) CloseModal() {
	s.mu.Lock()
	s.modal = ModalNone
	s.confirmYes = nil
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) Modal() (ModalKind, string, string, string, json.RawMessage) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.modal, s.modalUID, s.modalPID, s.modalEID, s.modalData
}
func (s *State) Confirm() (string, string, func()) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.confirmTitle, s.confirmBody, s.confirmYes
}
func (s *State) Changelog() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.changelog
}
func (s *State) Mileage() api.Mileage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mileage
}
func (s *State) Progress() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.progress
}

func (s *State) SetPlayerExpanded(v bool) {
	s.mu.Lock()
	s.playerExpanded = v
	s.mu.Unlock()
	s.invalidate()
}
func (s *State) PlayerExpanded() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playerExpanded
}
func (s *State) TogglePlaylist() {
	s.mu.Lock()
	s.playlistOpen = !s.playlistOpen
	s.mu.Unlock()
	s.invalidate()
}
func (s *State) PlaylistOpen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playlistOpen
}
func (s *State) SpeedOpen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.speedOpen
}
func (s *State) ToggleSpeed() {
	s.mu.Lock()
	s.speedOpen = !s.speedOpen
	s.mu.Unlock()
}
func (s *State) SetSpeed(v float64) {
	s.player.SetRate(v)
	s.mu.Lock()
	s.speedOpen = false
	s.mu.Unlock()
}

func (s *State) DownloadUpgrade() {
	s.mu.Lock()
	s.modal = ModalUpgrade
	s.progress = 0
	s.mu.Unlock()
	s.goDo(func() {
		if err := s.backend.Download(); err != nil {
			s.Say("下载失败：" + err.Error())
			return
		}
		s.Say("下载完成，点击安装即可更新")
	})
}

func (s *State) InstallUpgrade() {
	s.goDo(func() {
		if err := s.backend.Upgrade(); err != nil {
			s.Say("安装失败：" + err.Error())
		}
	})
}

func (s *State) TestProxy() {
	s.mu.RLock()
	ip, port := s.proxyIP, s.proxyPort
	s.mu.RUnlock()
	s.goDo(func() {
		res := s.backend.TestConnect("https://www.google.com", ip, port)
		if res.Flag {
			s.Say(fmt.Sprintf("连接成功：HTTP %d", res.Code))
		} else {
			s.Say(fmt.Sprintf("连接失败：%v", res.Err))
		}
	})
}
