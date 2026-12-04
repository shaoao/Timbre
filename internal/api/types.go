package api

import "encoding/json"

// Envelope is the response wrapper returned by the in-process xyz service.
type Envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type Image struct {
	PicURL string `json:"picUrl"`
}

type Color struct {
	Light string `json:"light"`
	Dark  string `json:"dark"`
}

type User struct {
	UID      string `json:"uid"`
	Nickname string `json:"nickname"`
	Bio      string `json:"bio"`
	Avatar   struct {
		Picture Image `json:"picture"`
	} `json:"avatar"`
	Relation          string `json:"relation"`
	IsBlockedByViewer bool   `json:"isBlockedByViewer"`
	IPLoc             string `json:"ipLoc"`
	MobilePhoneNumber string `json:"mobilePhoneNumber"`
	WechatUserInfo    struct {
		NickName string `json:"nickName"`
	} `json:"wechatUserInfo"`
	JikeUserInfo struct {
		Nickname string `json:"nickname"`
	} `json:"jikeUserInfo"`
}

type UserStats struct {
	FollowerCount      int `json:"followerCount"`
	FollowingCount     int `json:"followingCount"`
	SubscriptionCount  int `json:"subscriptionCount"`
	TotalPlayedSeconds int `json:"totalPlayedSeconds"`
}

type Podcast struct {
	PID                  string `json:"pid"`
	Title                string `json:"title"`
	Brief                string `json:"brief"`
	Description          string `json:"description"`
	Author               string `json:"author"`
	Image                Image  `json:"image"`
	Color                Color  `json:"color"`
	EpisodeCount         int    `json:"episodeCount"`
	SubscriptionCount    int    `json:"subscriptionCount"`
	PayEpisodeCount      int    `json:"payEpisodeCount"`
	SubscriptionStatus   string `json:"subscriptionStatus"`
	LatestEpisodePubDate string `json:"latestEpisodePubDate"`
	Podcasters           []struct {
		UID      string `json:"uid"`
		Nickname string `json:"nickname"`
		Avatar   struct {
			Picture Image `json:"picture"`
		} `json:"avatar"`
	} `json:"podcasters"`
	Contacts []struct {
		Type string `json:"type"`
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"contacts"`
}

type Trial struct {
	From         int    `json:"from"`
	To           int    `json:"to"`
	Segment      string `json:"segment"`
	FullDuration int    `json:"fullDuration"`
}

type Episode struct {
	EID         string  `json:"eid"`
	PID         string  `json:"pid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    int     `json:"duration"`
	Image       Image   `json:"image"`
	Podcast     Podcast `json:"podcast"`
	Media       struct {
		Source struct {
			URL string `json:"url"`
		} `json:"source"`
	} `json:"media"`
	PayType      string          `json:"payType"`
	Trial        *Trial          `json:"trial"`
	IsFavorited  bool            `json:"isFavorited"`
	IsOwned      bool            `json:"isOwned"`
	IsPlayed     bool            `json:"isPlayed"`
	IsFinished   bool            `json:"isFinished"`
	IsPicked     bool            `json:"isPicked"`
	CommentCount int             `json:"commentCount"`
	ClapCount    int             `json:"clapCount"`
	PlayCount    int             `json:"playCount"`
	PubDate      string          `json:"pubDate"`
	Shownotes    json.RawMessage `json:"shownotes"`
	// TranscriptMediaID identifies the ASR media behind the episode; the
	// player uses it when probing for a public transcript.
	TranscriptMediaID   string `json:"transcriptMediaId"`
	IsTranscriptEnabled bool   `json:"isTranscriptEnabled"`
}

type Comment struct {
	ID                string  `json:"id"`
	Text              string  `json:"text"`
	CreatedAt         string  `json:"createdAt"`
	LikeCount         int     `json:"likeCount"`
	ReplyCount        int     `json:"replyCount"`
	Liked             bool    `json:"liked"`
	Collected         bool    `json:"collected"`
	Pinned            bool    `json:"pinned"`
	IPLoc             string  `json:"ipLoc"`
	Level             int     `json:"level"`
	AuthorAssociation string  `json:"authorAssociation"`
	Author            User    `json:"author"`
	Episode           Episode `json:"episode"`
	Voice             struct {
		Duration int    `json:"duration"`
		URL      string `json:"url"`
	} `json:"voice"`
	Replies []Comment `json:"replies"`
}

type Mileage struct {
	TotalPlayedSeconds         int    `json:"totalPlayedSeconds"`
	LastSevenDayPlayedSeconds  int    `json:"lastSevenDayPlayedSeconds"`
	LastThirtyDayPlayedSeconds int    `json:"lastThirtyDayPlayedSeconds"`
	Tagline                    string `json:"tagline"`
}

type Sticker struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Issuer      string  `json:"issuer"`
	Number      string  `json:"number"`
	OwnedAt     string  `json:"ownedAt"`
	Scale       float32 `json:"scale"`
	Image       Image   `json:"image"`
}

type Pick struct {
	ID    string `json:"id"`
	Story struct {
		Text    string `json:"text"`
		Emotion string `json:"emotion"`
	} `json:"story"`
	User      User    `json:"user"`
	Episode   Episode `json:"episode"`
	PickedAt  string  `json:"pickedAt"`
	LikeCount int     `json:"likeCount"`
	IsLike    bool    `json:"isLike"`
}

type Preference struct {
	IsRecentPlayedHidden           bool `json:"isRecentPlayedHidden"`
	IsListenMileageHiddenInComment bool `json:"isListenMileageHiddenInComment"`
	IsStickerLibraryHidden         bool `json:"isStickerLibraryHidden"`
	IsStickerBoardHidden           bool `json:"isStickerBoardHidden"`
	RejectHotPush                  bool `json:"rejectHotPush"`
	RejectRecommendation           bool `json:"rejectRecommendation"`
}

// LoginResult holds the access/refresh tokens returned by login endpoints.
type LoginResult struct {
	AccessToken  string `json:"x-jike-access-token"`
	RefreshToken string `json:"x-jike-refresh-token"`
	Data         User   `json:"data"`
}

// Page is a generic paginated list response.
type Page struct {
	Data        json.RawMessage `json:"data"`
	LoadMoreKey json.RawMessage `json:"loadMoreKey"`
	TotalCount  int             `json:"totalCount"`
	Total       int             `json:"total"`
}
