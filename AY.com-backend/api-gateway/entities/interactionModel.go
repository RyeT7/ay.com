package entities

type GetUserLikesRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type GetUserBookmarksRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type LikeTweetRequest struct {
	UserID  string `json:"user_id" binding:"required"`
	TweetID string `json:"tweet_id" binding:"required"`
}

type BookmarkTweetRequest struct {
	UserID  string `json:"user_id" binding:"required"`
	TweetID string `json:"tweet_id" binding:"required"`
}

type FollowUserRequest struct {
	UserID      string `json:"user_id" binding:"required"`
	FollowingID string `json:"following_id" binding:"required"`
}
