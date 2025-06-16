package entities

type GetTweetsRequest struct {
	Category         []string `json:"category,omitempty"`
	Community        *string  `json:"community,omitempty"`
	RepliesTo        *string  `json:"replies_to,omitempty"`
	Cursor           *string  `json:"cursor,omitempty"`
	Limit            int      `json:"limit,omitempty"`
	FilterByUser     string   `json:"filter_by_user"`
	FilterByBookmark bool     `json:"filter_by_bookmark"`
	FilterByLike     bool     `json:"filter_by_like"`
	MediaOnly        bool     `json:"media_only"`
	OrderDescBy      string   `json:"orderDescBy"`
	OrderAscBy       string   `json:"orderAscBy"`
	ByFollowing      bool     `json:"byFollowing"`
	BySearch         bool     `json:"bySearch"`
	Query            string   `json:"query"`
}

type CreateTweetRequest struct {
	RepliedTo *string              `json:"replied_to,omitempty"`
	Category  []string             `json:"category,omitempty"`
	Community *string              `json:"community,omitempty"`
	Message   *TweetMessageRequest `json:"message,omitempty"`
	Poll      *TweetPollRequest    `json:"poll,omitempty"`
	Retweet   *RetweetRequest      `json:"retweet,omitempty"`
	Hashtags  []string             `json:"hashtags"`
}

type TweetMessageRequest struct {
	Content string       `json:"content" binding:"required"`
	Media   []TweetMedia `json:"tweet_media,omitempty"`
}

type TweetMedia struct {
	Media     []byte `json:"media" binding:"required"`
	MediaType string `json:"media_type" binding:"required"`
}

type TweetPollRequest struct {
	Content      string  `json:"content" binding:"required"`
	Participants *string `json:"participants" binding:"required"`
	Option1      string  `json:"option1" binding:"required"`
	Option2      string  `json:"option2" binding:"required"`
	Option3      *string `json:"option3,omitempty"`
	Option4      *string `json:"option4,omitempty"`
}

type RetweetRequest struct {
	TweetId string `json:"tweet_id" binding:"required"`
}

type GetTweetByIDRequest struct {
	TweetId string `json:"tweet_id" binding:"required"`
}

type DeleteTweetRequest struct {
	TweetID string `json:"tweet_id" binding:"required"`
}

type GetHashtags struct {
	Limit       int    `json:"limit"`
	OrderDescBy string `json:"orderDescBy"`
}
