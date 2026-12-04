package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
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
	ModalSubs      ModalKind = "subs"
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
	toast       string
	themeMode   string
	speakerMode bool
	offlineMode bool

	// The profile being viewed is kept apart from the signed-in user: opening
	// someone else's page must never change the avatar and name in the title
	// bar, nor replace the account's own statistics.
	viewedUser     api.User
	viewedStats    api.UserStats
	viewedPlayed   []api.Episode
	viewedPodcasts []api.Podcast
	viewedPicks    []api.Pick
	profileTab     int

	home      homeData
	search    searchData
	keyword   string
	searchTab int
	searchSeq int
	// contentScroll keeps the page position and lets the wheel own the
	// viewport instead of the content stretching it.
	contentScroll ui.ScrollState
	// viewTop, viewBottom and viewW describe the visible page area, in window
	// coordinates, so long pages can skip the sections that are off screen.
	viewTop    float32
	viewBottom float32
	viewW      float32
	lazyW      float32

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

	played      []api.Episode
	playEps     []api.Episode
	shownotesID string
	shownotesMD string
	mileage     api.Mileage
	stickers    []api.Sticker
	pickDays    []pickDay
	pickMore    json.RawMessage
	picksBusy   bool
	blocked     []api.User
	followers   []api.User
	followKind  string
	profileSubs []api.Podcast
	stickerSel  int

	comments        []api.Comment
	commentEID      string
	commentsLoading bool
	commentsMore    json.RawMessage
	commentsTotal   int
	replyTo         string
	liveCount       string
	liveAt          time.Time
	commentSort     int
	currentEp       api.Episode

	// Reply threads are fetched on demand and remembered per primary
	// comment, so expanding a reply list costs one request at most.
	replyThreads map[string][]api.Comment
	replyOpen    map[string]bool
	replyLoading map[string]bool

	// Full-screen player state: the right-hand panel can show subtitles, the
	// episode's comments or its shownotes, and the subtitle list follows the
	// playhead with a gliding scroll.
	playerTab         int
	transcript        []api.TranscriptLine
	transcriptEID     string
	transcriptKind    string
	transcriptLoading bool
	transcriptIndex   int
	transcriptScroll  ui.ScrollState

	// Volume flyout in the player bar: hovering the speaker opens it, and it
	// stays while the pointer is inside the panel.
	volumeOpen bool
	volumeHot  bool
	// volumeLeaveAt delays closing just long enough to cross the gap
	// between the speaker and the rail above it.
	volumeLeaveAt time.Time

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

	// Built-in web login (fallback): a native web view loads the official
	// Xiaoyuzhou account site, and the session is read from its cookies once
	// the user has signed in there.
	webLogin    bool
	webBusy     bool
	webView     *mygo.WebView
	webSession  *mygo.Session
	webViewMake func(*mygo.Session) (*mygo.WebView, error)
	webPolling  bool
	// webStuck is set when the account page never navigated away from the
	// app's built-in frontend, which lets the overlay offer a reload.
	webStuck bool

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
		replyThreads: map[string][]api.Comment{},
		replyOpen:    map[string]bool{},
		replyLoading: map[string]bool{},
	}
	if s.themeMode == "" {
		s.themeMode = "system"
	}
	if err := viper.WriteConfig(); err != nil {
		log.Printf("保存配置失败: %v", err)
	}
	p.OnChange = func() { s.invalidate() }
	p.OnEnded = func(item player.Item) { s.onEpisodeEnded(item) }
	accentInvalidate = s.invalidate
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
	s.toast = text
	s.mu.Unlock()
	s.invalidate()
}

// ConsumeToast hands the pending message to the render loop, which is the only
// place allowed to add a toast to the context.
func (s *State) ConsumeToast() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	text := s.toast
	s.toast = ""
	return text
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
		// The business API starts in its own goroutine, so the very first
		// launch of the process can reach Profile before the port is open.
		// Waiting here is what keeps a saved login from looking expired on
		// every cold start.
		for i := 0; i < 40 && !s.client.Ready(); i++ {
			time.Sleep(200 * time.Millisecond)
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
		s.LoadSubscriptions()
		go func() {
			if list, err := s.client.PlayedList(user.UID); err == nil {
				s.mu.Lock()
				s.played = list
				s.mu.Unlock()
				s.invalidate()
			}
		}()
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
	s.contentScroll.Y = 0
	s.mu.Lock()
	if r == RoutePodcast {
		s.pid = pid
	}
	if uid != "" {
		s.uid = uid
	}
	same := len(s.history) > 0 && s.at >= 0 && s.at < len(s.history) &&
		s.history[s.at].route == r && s.history[s.at].pid == pid
	if !same {
		// Coming back from a Back() drops the forward entries, as a browser
		// does; otherwise the arrows would point at stale destinations.
		if s.at < 0 {
			s.at = 0
		}
		if s.at < len(s.history) {
			s.history = s.history[s.at:]
		}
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
	s.contentScroll.Y = 0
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
	s.contentScroll.Y = 0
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

func (s *State) ViewingUID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewedUser.UID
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
		eps, err := s.client.EpisodeList(pid, "desc", nil)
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

func (s *State) SetProfileTab(tab int) {
	s.mu.Lock()
	s.profileTab = tab
	s.mu.Unlock()
}

// LoadProfile loads the page of uid without touching the signed-in user.
func (s *State) LoadProfile(uid string) {
	s.mu.Lock()
	s.viewedUser = api.User{UID: uid}
	s.viewedPlayed = nil
	s.viewedPodcasts = nil
	s.viewedPicks = nil
	s.mu.Unlock()
	s.goDo(func() {
		user, err := s.client.GetProfile(uid)
		if err == nil {
			s.mu.Lock()
			s.viewedUser = user
			s.mu.Unlock()
		}
		if stats, err := s.client.UserStats(uid); err == nil {
			s.mu.Lock()
			s.viewedStats = stats
			s.mu.Unlock()
		}
		if played, err := s.client.PlayedList(uid); err == nil {
			s.mu.Lock()
			s.viewedPlayed = played
			s.mu.Unlock()
		}
		if pods, err := s.client.OwnedPodcasts(uid); err == nil {
			s.mu.Lock()
			s.viewedPodcasts = pods
			s.mu.Unlock()
		}
		if picks, err := s.client.PickRecent(uid, nil); err == nil {
			var list []api.Pick
			_ = json.Unmarshal(picks.Data, &list)
			s.mu.Lock()
			s.viewedPicks = list
			s.mu.Unlock()
		}
	})
}

// ProfileView returns the profile on screen and its own content.
func (s *State) ProfileView() (api.User, api.UserStats, []api.Episode, []api.Podcast, []api.Pick, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewedUser, s.viewedStats,
		append([]api.Episode(nil), s.viewedPlayed...),
		append([]api.Podcast(nil), s.viewedPodcasts...),
		append([]api.Pick(nil), s.viewedPicks...),
		s.profileTab
}

func (s *State) refreshStats(uid string) error {
	stats, err := s.client.UserStats(uid)
	if err == nil {
		s.mu.Lock()
		if uid != "" && uid == s.user.UID {
			s.stats = stats
		} else {
			s.viewedStats = stats
		}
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
	// Update the view model at once; waiting for the round trip made the
	// switch visibly jump back before it settled.
	s.mu.Lock()
	switch key {
	case "isRecentPlayedHidden":
		s.preference.IsRecentPlayedHidden = value
	case "isListenMileageHiddenInComment":
		s.preference.IsListenMileageHiddenInComment = value
	case "isStickerLibraryHidden":
		s.preference.IsStickerLibraryHidden = value
	case "isStickerBoardHidden":
		s.preference.IsStickerBoardHidden = value
	case "rejectHotPush":
		s.preference.RejectHotPush = value
	case "rejectRecommendation":
		s.preference.RejectRecommendation = value
	}
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		if err := s.client.PreferenceUpdate(key, value); err != nil {
			s.Say("更新偏好失败：" + err.Error())
			return
		}
		_ = s.refreshPreference()
	})
}

// LoadPlayed refreshes the "recently played" section of the profile on screen.
func (s *State) LoadPlayed(uid string) {
	s.goDo(func() {
		list, err := s.client.PlayedList(uid)
		if err == nil {
			s.mu.Lock()
			s.viewedPlayed = list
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

func (s *State) SelectSticker(i int) {
	s.mu.Lock()
	s.stickerSel = i
	s.mu.Unlock()
}

func (s *State) SelectedSticker() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stickerSel
}

// pickItem is one editorial pick: the episode, the editor's comment and a few
// recent listeners shown as avatars.
type pickItem struct {
	Comment         api.Comment `json:"comment"`
	Episode         api.Episode `json:"episode"`
	RecentAudiences []api.User  `json:"recentAudiences"`
}

// pickDay groups the picks of a single day, which is how the history page is
// laid out.
type pickDay struct {
	Date  string     `json:"date"`
	Picks []pickItem `json:"picks"`
}

func (s *State) LoadPicks() {
	s.mu.Lock()
	s.pickDays = nil
	s.pickMore = nil
	s.picksBusy = true
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		list, err := s.client.EditorPickHistory(nil)
		if err != nil {
			s.Say("加载精选历史失败：" + err.Error())
			s.mu.Lock()
			s.picksBusy = false
			s.mu.Unlock()
			return
		}
		var days []pickDay
		_ = json.Unmarshal(list.Data, &days)
		s.mu.Lock()
		s.pickDays = mergePickDays(nil, days)
		s.pickMore = list.LoadMoreKey
		s.picksBusy = false
		s.mu.Unlock()
		s.invalidate()
	})
}

// LoadMorePicks appends the next page of history, merging days that are split
// across page boundaries.
func (s *State) LoadMorePicks() {
	s.mu.RLock()
	more := append(json.RawMessage(nil), s.pickMore...)
	busy := s.picksBusy
	s.mu.RUnlock()
	if busy || len(more) == 0 || string(more) == "null" {
		return
	}
	s.mu.Lock()
	s.picksBusy = true
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		var key any
		_ = json.Unmarshal(more, &key)
		list, err := s.client.EditorPickHistory(key)
		var days []pickDay
		if err == nil {
			_ = json.Unmarshal(list.Data, &days)
		}
		s.mu.Lock()
		if err == nil {
			s.pickDays = mergePickDays(s.pickDays, days)
			s.pickMore = list.LoadMoreKey
		}
		s.picksBusy = false
		s.mu.Unlock()
		s.invalidate()
	})
}

func mergePickDays(dst, add []pickDay) []pickDay {
	for _, d := range add {
		merged := false
		for i := range dst {
			if dst[i].Date == d.Date {
				dst[i].Picks = append(dst[i].Picks, d.Picks...)
				merged = true
				break
			}
		}
		if !merged {
			dst = append(dst, d)
		}
	}
	return dst
}

func (s *State) PickDays() ([]pickDay, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	more := len(s.pickMore) > 0 && string(s.pickMore) != "null"
	return s.pickDays, more, s.picksBusy
}

func (s *State) Search(keyword string) {
	s.mu.Lock()
	s.keyword = keyword
	s.searchSeq++
	seq := s.searchSeq
	s.search.Loading = strings.TrimSpace(keyword) != ""
	s.mu.Unlock()
	s.invalidate()
	if strings.TrimSpace(keyword) == "" {
		return
	}
	s.goDo(func() { s.searchNow(keyword, seq) })
}

// SearchLive is the type-ahead path used by the top bar: it switches to the
// results page at once and debounces the request so typing stays light.
func (s *State) SearchLive() {
	s.mu.Lock()
	kw := s.keyword
	s.searchSeq++
	seq := s.searchSeq
	s.route = RouteSearch
	s.search.Loading = strings.TrimSpace(kw) != ""
	s.mu.Unlock()
	s.invalidate()
	if strings.TrimSpace(kw) == "" {
		return
	}
	go func() {
		time.Sleep(320 * time.Millisecond)
		s.mu.RLock()
		current := s.searchSeq
		s.mu.RUnlock()
		if current != seq {
			return
		}
		s.searchNow(kw, seq)
	}()
}

func (s *State) searchNow(keyword string, seq int) {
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
	// A newer keystroke won; drop this late answer.
	if s.searchSeq == seq {
		s.search = searchData{Podcasts: podcasts, Episodes: episodes, Users: users}
	}
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) SearchLoading() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.search.Loading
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
		if ep.PID != "" && ep.PID == s.podcast.PID {
			// Keep the podcast's episode order for prev/next and auto-play.
			s.playEps = append([]api.Episode(nil), s.podcastEps...)
		}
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
		if s.PlayerExpanded() {
			s.LoadComments(ep.EID)
			s.LoadLiveCount(ep.EID)
			s.LoadTranscript(ep)
		}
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
	// Continue with the next episode of the podcast the user was listening
	// to, which is what both the web player and the app do.
	s.PlaySibling(1)
}

// PlaySibling moves to the previous/next episode of the podcast currently on
// screen. The player's own queue only holds resolved URLs, so it cannot move
// through a podcast before each episode has been opened; this resolves the
// neighbour on demand instead.
func (s *State) PlaySibling(delta int) {
	s.mu.RLock()
	eps := append([]api.Episode(nil), s.playEps...)
	cur := s.currentEp
	s.mu.RUnlock()
	if len(eps) == 0 || cur.EID == "" {
		if delta > 0 {
			s.player.PlayNext()
		} else {
			s.player.PlayPrev()
		}
		return
	}
	idx := -1
	for i, ep := range eps {
		if ep.EID == cur.EID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	next := idx + delta
	if next < 0 || next >= len(eps) {
		if delta > 0 {
			s.Say("已经是最后一集啦")
		} else {
			s.Say("已经是第一集啦")
		}
		return
	}
	s.PlayEpisode(eps[next], true, 0)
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
	target := !ep.IsFavorited
	s.mu.Lock()
	if s.currentEp.EID == ep.EID {
		s.currentEp.IsFavorited = target
	}
	for i := range s.podcastEps {
		if s.podcastEps[i].EID == ep.EID {
			s.podcastEps[i].IsFavorited = target
		}
	}
	for i := range s.playEps {
		if s.playEps[i].EID == ep.EID {
			s.playEps[i].IsFavorited = target
		}
	}
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		if err := s.client.FavoriteEpisodeUpdate(ep.EID, target); err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.Say("已更新收藏")
		if s.Route() == RouteFavorites {
			s.LoadFavorites()
		}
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
		s.followKind = kind
		s.modal = ModalFollow
		s.mu.Unlock()
	})
}

// LoadProfileSubscriptions opens the subscription list of a user, mirroring
// the tappable "订阅" stat on the profile.
func (s *State) LoadProfileSubscriptions(uid string) {
	s.goDo(func() {
		list, err := s.client.Subscription(uid, nil)
		if err != nil {
			s.Say("加载订阅失败：" + err.Error())
			return
		}
		var pods []api.Podcast
		_ = json.Unmarshal(list.Data, &pods)
		s.mu.Lock()
		s.profileSubs = pods
		s.modal, s.modalUID = ModalSubs, uid
		s.mu.Unlock()
	})
}

func (s *State) ProfileSubscriptions() []api.Podcast {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.Podcast(nil), s.profileSubs...)
}

func (s *State) FollowKind() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.followKind
}

func (s *State) Followers() []api.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]api.User(nil), s.followers...)
}

func (s *State) LoadLiveCount(eid string) {
	s.goDo(func() {
		raw, err := s.client.LiveCount(eid)
		if err != nil {
			return
		}
		var d struct {
			AudiencesCountText string `json:"audiencesCountText"`
			Data               struct {
				AudiencesCountText string `json:"audiencesCountText"`
			} `json:"data"`
		}
		_ = json.Unmarshal(raw, &d)
		count := d.AudiencesCountText
		if count == "" {
			count = d.Data.AudiencesCountText
		}
		s.mu.Lock()
		if s.liveCount != count {
			s.liveCount = count
			s.invalidate()
		}
		s.mu.Unlock()
	})
}

func (s *State) LiveCount() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.liveCount
}

// TickLive refreshes the listener count while the room is open, at most every
// half minute, so the badge stays truthful without a request storm.
func (s *State) TickLive() {
	if !s.PlayerExpanded() {
		return
	}
	s.mu.Lock()
	if time.Since(s.liveAt) < 30*time.Second {
		s.mu.Unlock()
		return
	}
	s.liveAt = time.Now()
	eid := s.player.Current().EID
	s.mu.Unlock()
	if eid != "" {
		s.LoadLiveCount(eid)
	}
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
	s.commentsMore = nil
	s.commentsTotal = 0
	s.replyThreads = map[string][]api.Comment{}
	s.replyOpen = map[string]bool{}
	s.commentsLoading = eid != ""
	s.mu.Unlock()
	s.invalidate()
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
			s.mu.Lock()
			s.commentsLoading = false
			s.mu.Unlock()
			return
		}
		var comments []api.Comment
		_ = json.Unmarshal(list.Data, &comments)
		s.mu.Lock()
		if s.commentEID == eid {
			s.comments = comments
			s.commentsMore = list.LoadMoreKey
			s.commentsTotal = list.TotalCount
			s.commentsLoading = false
		}
		s.mu.Unlock()
	})
}

// LoadMoreComments appends the next page of primary comments. It no-ops
// while a load is in flight or when the service says there is no more.
func (s *State) LoadMoreComments() {
	s.mu.RLock()
	eid := s.commentEID
	more := append(json.RawMessage(nil), s.commentsMore...)
	loading := s.commentsLoading
	s.mu.RUnlock()
	if eid == "" || loading || len(more) == 0 || string(more) == "null" {
		return
	}
	s.mu.Lock()
	s.commentsLoading = true
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		var key any
		_ = json.Unmarshal(more, &key)
		order := "HOT"
		s.mu.RLock()
		if s.commentSort == 1 {
			order = "TIME"
		}
		s.mu.RUnlock()
		list, err := s.client.CommentPrimary(order, eid, "EPISODE", key)
		if err != nil {
			s.mu.Lock()
			s.commentsLoading = false
			s.mu.Unlock()
			s.invalidate()
			return
		}
		var comments []api.Comment
		_ = json.Unmarshal(list.Data, &comments)
		s.mu.Lock()
		if s.commentEID == eid {
			s.comments = append(s.comments, comments...)
			s.commentsMore = list.LoadMoreKey
			s.commentsLoading = false
		}
		s.mu.Unlock()
		s.invalidate()
	})
}

// CommentsPage reports the loaded comments, the total the service announced
// and whether more can be fetched.
func (s *State) CommentsPage() ([]api.Comment, int, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	more := len(s.commentsMore) > 0 && string(s.commentsMore) != "null"
	return s.comments, s.commentsTotal, more, s.commentsLoading
}

// ToggleReplies expands or folds a comment's replies, fetching the full
// thread the first time it is opened.
func (s *State) ToggleReplies(cm api.Comment) {
	s.mu.Lock()
	open := !s.replyOpen[cm.ID]
	s.replyOpen[cm.ID] = open
	loaded := len(s.replyThreads[cm.ID]) > 0
	need := open && !loaded && (cm.ReplyCount > 0 || len(cm.Replies) > 0)
	s.replyLoading[cm.ID] = need
	s.mu.Unlock()
	s.invalidate()
	if !need {
		return
	}
	s.goDo(func() {
		list, err := s.client.CommentThread(cm.ID, "SMART")
		var replies []api.Comment
		if err == nil {
			_ = json.Unmarshal(list.Data, &replies)
		}
		if len(replies) == 0 {
			replies = cm.Replies
		}
		s.mu.Lock()
		s.replyThreads[cm.ID] = replies
		s.replyLoading[cm.ID] = false
		s.mu.Unlock()
		s.invalidate()
	})
}

// Replies returns a comment's replies and whether its thread is open.
func (s *State) Replies(cm api.Comment) ([]api.Comment, bool, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	replies, ok := s.replyThreads[cm.ID]
	if !ok || len(replies) == 0 {
		replies = cm.Replies
	}
	return replies, s.replyOpen[cm.ID], s.replyLoading[cm.ID]
}

func (s *State) CommentsLoading() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.commentsLoading
}

// PlayerTab is the full-screen player's right panel: 0 subtitles, 1 comments,
// 2 shownotes.
func (s *State) PlayerTab() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.playerTab
}

func (s *State) SetPlayerTab(tab int) {
	s.mu.Lock()
	s.playerTab = tab
	s.mu.Unlock()
	s.invalidate()
}

// Transcript returns the timed lines, whether they are a real transcript or a
// shownotes timeline, and whether the load is still running.
func (s *State) Transcript() ([]api.TranscriptLine, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// The loader replaces the slice instead of appending to it, so handing
	// out the current backing array is safe and saves a copy each frame.
	return s.transcript, s.transcriptKind, s.transcriptLoading
}

// LoadTranscript prefers the service's transcript and falls back to the
// timestamps the shownotes already carry, so the panel always has content.
func (s *State) LoadTranscript(ep api.Episode) {
	if ep.EID == "" {
		return
	}
	s.mu.Lock()
	if s.transcriptEID == ep.EID {
		s.mu.Unlock()
		return
	}
	s.transcriptEID = ep.EID
	s.transcript = nil
	s.transcriptKind = ""
	s.transcriptLoading = true
	s.transcriptIndex = 0
	s.mu.Unlock()
	s.invalidate()
	s.goDo(func() {
		lines, official := s.client.EpisodeTranscript(ep.EID, ep.TranscriptMediaID)
		kind := "字幕"
		if !official || len(lines) == 0 {
			kind = "时间轴"
			duration := float64(ep.Duration)
			if duration <= 0 {
				duration = s.player.Duration()
			}
			lines = timelineFromShownotes(s.Shownotes(ep), duration)
		}
		s.mu.Lock()
		if s.transcriptEID == ep.EID {
			s.transcript = lines
			s.transcriptKind = kind
			s.transcriptLoading = false
			// With no timeline there is nothing to follow, so the room opens
			// on the comments instead of an empty panel.
			if len(lines) == 0 && s.playerExpanded && s.playerTab == 0 {
				s.playerTab = 1
			}
		}
		s.mu.Unlock()
		s.invalidate()
	})
}

func (s *State) CurrentEpisode() api.Episode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentEp
}

// Shownotes converts the episode's HTML shownotes once; doing it every frame
// made long show notes visibly heavy.
func (s *State) Shownotes(ep api.Episode) string {
	s.mu.RLock()
	if ep.EID != "" && s.shownotesID == ep.EID {
		text := s.shownotesMD
		s.mu.RUnlock()
		return text
	}
	s.mu.RUnlock()
	text := shownotesText(ep.Shownotes)
	s.mu.Lock()
	s.shownotesID, s.shownotesMD = ep.EID, text
	s.mu.Unlock()
	return text
}

func (s *State) Comments() []api.Comment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.comments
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
	s.mu.RLock()
	eid := s.commentEID
	s.mu.RUnlock()
	if eid == "" {
		eid = s.player.Current().EID
	}
	if eid == "" || strings.TrimSpace(text) == "" {
		return
	}
	s.goDo(func() {
		if _, err := s.client.CommentCreate(text, eid, "EPISODE", replyTo); err != nil {
			s.Say("发表评论失败：" + err.Error())
			return
		}
		s.Say("评论已发表")
		s.SetReplyTo("")
		s.LoadComments(eid)
	})
}

func (s *State) LikeComment(c api.Comment) {
	s.goDo(func() {
		if err := s.client.CommentLikeUpdate(c.ID, !c.Liked); err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.reloadComments()
	})
}

func (s *State) ToggleCollectComment(c api.Comment) {
	s.goDo(func() {
		var err error
		if c.Collected {
			err = s.client.CommentCollectRemove(c.ID)
		} else {
			err = s.client.CommentCollectCreate(c.ID)
		}
		if err != nil {
			s.Say("操作失败：" + err.Error())
			return
		}
		s.Say("已更新收藏")
		s.reloadComments()
	})
}

// reloadComments refreshes the list the user is currently looking at, whether
// that is the player sheet or a standalone comment drawer.
func (s *State) reloadComments() {
	s.mu.RLock()
	eid := s.commentEID
	s.mu.RUnlock()
	if eid == "" {
		eid = s.player.Current().EID
	}
	if eid != "" {
		s.LoadComments(eid)
	}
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

// SendCode opens the official Aliyun captcha page in the browser. Xiaoyuzhou
// now rejects SMS requests without a captcha token, so this is the only path
// that keeps phone login working without tripping its risk control.
func (s *State) SendCode() {
	phone := normalizePhone(s.Phone())
	if !validPhone(phone) {
		s.Say("请输入正确的手机号")
		return
	}
	if s.Countdown() > 0 {
		return
	}
	s.goDo(func() {
		url, err := api.StartCaptchaFlow(phone, "+86", func(param string) error {
			if err := s.client.SendCodeWithCaptcha(phone, "+86", param); err != nil {
				return err
			}
			s.beginSendCountdown()
			s.Say("验证码已发送，请回到本窗口输入")
			return nil
		})
		if err != nil {
			s.Say("验证码发送失败：" + err.Error() + "。可改用「网页版登录」。")
			return
		}
		if err := bridge.OpenURL(url); err != nil {
			s.Say("无法打开验证页面：" + err.Error())
			return
		}
		s.Say("已打开浏览器，完成人机验证后验证码会发送到手机")
	})
}

func (s *State) beginSendCountdown() {
	s.mu.Lock()
	s.sendCountdown = 60
	s.lastSend = time.Now()
	s.mu.Unlock()
	s.invalidate()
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
		// The login response carries the profile, but fetch it again when the
		// shape is unexpected so the header never shows an empty account.
		if user.UID == "" {
			if profile, perr := s.client.Profile(); perr == nil {
				user = profile
			}
		}
		if user.UID != "" {
			_ = api.CacheProfile(user)
		}
		s.mu.Lock()
		s.user = user
		s.loggedIn = true
		s.mu.Unlock()
		if user.Nickname != "" {
			s.Say(fmt.Sprintf("欢迎，%s", user.Nickname))
		} else {
			s.Say("登录成功")
		}
		s.LoadHome()
		if user.UID != "" {
			go func() { _ = s.refreshStats(user.UID) }()
			go func() { _ = s.refreshPreference() }()
		}
		s.setRoute(RouteHome)
	})
}

func (s *State) StartQRLogin() {
	s.mu.Lock()
	if s.qrCreating || (s.qrURL != "" && (s.qrStatus == "WAITING" || s.qrStatus == "SCANNED")) {
		s.mu.Unlock()
		return
	}
	s.qrCreating = true
	s.qrURL, s.qrID, s.qrStatus, s.qrPollErrors = "", "", "CREATING", 0
	s.mu.Unlock()
	s.invalidate()

	s.goDo(func() {
		url, id, err := s.client.QRCodeCreate()

		s.mu.Lock()
		s.qrCreating = false
		if err != nil || url == "" {
			s.qrURL, s.qrID, s.qrStatus = "", "", "FAILED"
			s.mu.Unlock()
			s.invalidate()
			if err != nil {
				s.Say("创建二维码失败：" + err.Error())
			} else {
				s.Say("创建二维码失败：服务返回为空")
			}
			return
		}
		s.qrURL, s.qrID, s.qrStatus = url, id, "WAITING"
		s.mu.Unlock()
		s.invalidate()

		s.pollQRLogin(id)
	})
}

// pollQRLogin follows one code until it is confirmed, expires or the user
// leaves. The delay is jittered and backs off after failures: a steady,
// machine-precise one-second loop is exactly the pattern risk control watches for.
func (s *State) pollQRLogin(id string) {
	for i := 0; i < 120; i++ {
		s.mu.RLock()
		currentID, login, errs := s.qrID, s.loggedIn, s.qrPollErrors
		s.mu.RUnlock()
		if currentID != id || login {
			return
		}
		time.Sleep(qrPollDelay(errs))

		status, access, refresh, err := s.client.QRCodeLogin(id)
		if err != nil {
			// A 400 means the code is gone: expired, used or unknown. Stop
			// polling and let the user ask for a new one.
			var se *api.HTTPStatusError
			if errors.As(err, &se) && (se.Code == http.StatusBadRequest || se.Code == http.StatusUnauthorized) {
				// The panel itself tells the user the code is no longer usable.
				s.setQRStatus("EXPIRED")
				return
			}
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
		s.setQRStatus(status)
		if access != "" {
			s.finishQRLogin(access, refresh)
			return
		}
		if status == "EXPIRED" || status == "USED" {
			s.setQRStatus("EXPIRED")
			return
		}
	}
	s.setQRStatus("EXPIRED")
}

// finishQRLogin stores the scanned session, loads the profile and enters the
// app. Every step reports progress so a failed request never leaves the
// window silently sitting on the login page.
func (s *State) finishQRLogin(access, refresh string) {
	s.setQRStatus("USED")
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
		s.user = user
		s.mu.Unlock()
	}

	s.mu.Lock()
	s.loggedIn = true
	s.mu.Unlock()

	if user.Nickname != "" {
		s.Say(fmt.Sprintf("欢迎，%s", user.Nickname))
	} else if err != nil {
		s.Say("已登录，但获取个人资料失败：" + err.Error())
	} else {
		s.Say("登录成功")
	}

	s.LoadHome()
	if user.UID != "" {
		go func() { _ = s.refreshStats(user.UID) }()
		go func() { _ = s.refreshPreference() }()
	}
	s.setRoute(RouteHome)
}

func (s *State) setQRStatus(status string) {
	s.mu.Lock()
	changed := s.qrStatus != status
	if changed {
		s.qrStatus = status
		s.qrPollErrors = 0
	}
	s.mu.Unlock()
	if changed {
		s.invalidate()
	}
}

// qrPollDelay keeps polling human-paced: about 1.1s with jitter, slowing
// down after failures so a flaky network never turns into a request flood.
func qrPollDelay(errs int) time.Duration {
	base := 1100 * time.Millisecond
	if errs > 0 {
		extra := time.Duration(errs) * 700 * time.Millisecond
		if extra > 4*time.Second {
			extra = 4 * time.Second
		}
		base += extra
	}
	jitter := time.Duration(time.Now().UnixNano()%400) * time.Millisecond
	return base + jitter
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
	if changed && v == 0 {
		// Leaving the QR page abandons the code, as the web client does: a
		// later confirmation must not log in behind the SMS form.
		s.qrURL, s.qrID, s.qrStatus = "", "", ""
	}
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

// SetWebLoginFactory wires the native web view used by the fallback login.
// main.go sets it once the window exists; tests leave it nil.
func (s *State) SetWebLoginFactory(sess *mygo.Session, make func(*mygo.Session) (*mygo.WebView, error)) {
	s.mu.Lock()
	s.webSession, s.webViewMake = sess, make
	s.mu.Unlock()
}

// WebLoginURL is the official sign-in form served inside the fallback web
// view. The site's root is a placeholder ("This is Template App") and
// /login is only a layout; the form itself is the index route /login/.
const WebLoginURL = "https://accounts.xiaoyuzhoufm.com/login/?redirectURL=https%3A%2F%2Fwww.xiaoyuzhoufm.com%2F"

// webLoginPageOK reports whether the embedded browser is on a real Xiaoyuzhou
// page rather than the account site's placeholder root.
func webLoginPageOK(current string) bool {
	if current == "" || strings.HasPrefix(current, "mygo://") || strings.HasPrefix(current, "about:") {
		return false
	}
	u, err := url.Parse(current)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Host)
	if host == "accounts.xiaoyuzhoufm.com" {
		return u.Path != "" && u.Path != "/"
	}
	return strings.HasSuffix(host, "xiaoyuzhoufm.com")
}

func (s *State) IsWebLoginOpen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.webLogin
}

func (s *State) WebLoginView() *mygo.WebView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.webView
}

// OpenWebLogin shows the official Xiaoyuzhou account site inside the window.
// Signing in there writes the same session cookies the app uses, so the
// account, subscriptions and history are exactly those of the web client.
func (s *State) OpenWebLogin() {
	s.mu.Lock()
	if s.webViewMake == nil {
		s.mu.Unlock()
		s.Say("当前环境不支持内置网页登录，请使用扫码登录")
		return
	}
	s.webLogin = true
	s.webBusy = true
	sess, make := s.webSession, s.webViewMake
	s.mu.Unlock()
	s.invalidate()

	s.goDo(func() {
		if sess == nil {
			sess = mygo.NewSession("xiaoyuzhou-web")
			s.mu.Lock()
			s.webSession = sess
			s.mu.Unlock()
		}
		view, err := make(sess)
		s.mu.Lock()
		s.webBusy = false
		if err != nil {
			s.webLogin = false
			s.mu.Unlock()
			s.Say("网页登录启动失败：" + err.Error())
			return
		}
		s.webView = view
		already := s.webPolling
		s.webPolling = true
		s.webStuck = false
		s.mu.Unlock()
		s.invalidate()
		// The URL in NewWebView is loaded asynchronously. If the page ends up
		// on the app's own frontend (a blank/scheme-less URL), navigate it to
		// the account site explicitly instead of leaving the template page.
		go s.ensureWebLoginPage(view)
		if !already {
			s.pollWebLogin()
		}
	})
}

// ensureWebLoginPage checks where the web view landed shortly after creation
// and forces the account site when the app frontend is showing instead.
func (s *State) ensureWebLoginPage(view *mygo.WebView) {
	if view == nil {
		return
	}
	time.Sleep(1200 * time.Millisecond)
	if view.IsDestroyed() {
		return
	}
	current := view.Page().URL()
	if !webLoginPageOK(current) {
		log.Printf("网页登录：当前页面是 %q，重新加载 %s", current, WebLoginURL)
		_ = view.Page().LoadURL(WebLoginURL)
	}
	time.Sleep(1800 * time.Millisecond)
	if view.IsDestroyed() {
		return
	}
	current = view.Page().URL()
	stuck := !webLoginPageOK(current)
	s.mu.Lock()
	if s.webView == view {
		s.webStuck = stuck
	}
	s.mu.Unlock()
	s.invalidate()
}

// ReloadWebLogin sends the embedded browser back to the account site.
func (s *State) ReloadWebLogin() {
	s.mu.RLock()
	view := s.webView
	s.mu.RUnlock()
	if view == nil || view.IsDestroyed() {
		return
	}
	_ = view.Page().LoadURL(WebLoginURL)
	s.mu.Lock()
	s.webStuck = false
	s.mu.Unlock()
	s.invalidate()
}

func (s *State) WebLoginStuck() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.webStuck
}

func (s *State) CloseWebLogin() {
	s.mu.Lock()
	view := s.webView
	s.webView = nil
	s.webLogin = false
	s.webPolling = false
	s.webStuck = false
	s.mu.Unlock()
	if view != nil {
		view.Destroy()
	}
	s.invalidate()
}

// pollWebLogin watches the web view's cookies for the session tokens. It runs
// while the panel is open and stops as soon as they appear or it is closed.
func (s *State) pollWebLogin() {
	for i := 0; i < 600; i++ {
		time.Sleep(1200 * time.Millisecond)
		s.mu.RLock()
		open, sess := s.webLogin, s.webSession
		s.mu.RUnlock()
		if !open || sess == nil {
			return
		}
		access, refresh := readWebTokens(sess)
		if access == "" || refresh == "" {
			continue
		}
		s.finishWebLogin(access, refresh)
		return
	}
	s.Say("网页登录超时，请关闭窗口后重试")
}

func readWebTokens(sess *mygo.Session) (access, refresh string) {
	// Read every cookie in the login session: the account site may set
	// host-only cookies on accounts.xiaoyuzhoufm.com rather than the parent
	// domain, and either is fine here.
	list, err := sess.Cookies.List(mygo.CookieFilter{})
	if err != nil {
		return "", ""
	}
	for _, c := range list {
		switch strings.ToLower(c.Name) {
		case "x-jike-access-token":
			access = strings.TrimSpace(c.Value)
		case "x-jike-refresh-token":
			refresh = strings.TrimSpace(c.Value)
		}
	}
	return access, refresh
}

func (s *State) finishWebLogin(access, refresh string) {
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
	}
	s.mu.Lock()
	s.webLogin = false
	s.webPolling = false
	view := s.webView
	s.webView = nil
	if user.UID != "" {
		s.user = user
	}
	s.loggedIn = true
	s.mu.Unlock()
	if view != nil {
		view.Destroy()
	}
	if user.Nickname != "" {
		s.Say(fmt.Sprintf("欢迎，%s", user.Nickname))
	} else {
		s.Say("网页版登录成功")
	}
	s.LoadHome()
	if user.UID != "" {
		go func() { _ = s.refreshStats(user.UID) }()
		go func() { _ = s.refreshPreference() }()
	}
	s.setRoute(RouteHome)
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
	s.stickerSel = -1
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

// OverlayOpen reports whether a blocking overlay is up, so the page behind it
// can be blurred and dimmed as a whole.
func (s *State) OverlayOpen() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.modal != ModalNone || s.playlistOpen || s.webLogin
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
	eid := s.player.Current().EID
	load := v && eid != "" && s.commentEID != eid
	if v {
		s.playerTab = 0
		s.transcriptIndex = 0
	}
	s.mu.Unlock()
	s.invalidate()
	if v {
		// Opening the sheet must fetch the episode's comments, listeners and
		// subtitles; without this the panel only ever showed empty states.
		if load {
			s.LoadComments(eid)
		}
		if eid != "" {
			s.LoadLiveCount(eid)
		}
		s.LoadTranscript(s.CurrentEpisode())
	}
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

// ClosePlaylist syncs a close the drawer itself reported, so the host can stop
// mounting it instead of leaving a hidden instance behind.
func (s *State) ClosePlaylist() {
	s.mu.Lock()
	s.playlistOpen = false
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
