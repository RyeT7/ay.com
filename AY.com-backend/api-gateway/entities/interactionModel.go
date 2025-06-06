package entities

type GetUserLikesRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type GetUserBookmarksRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type LikeTweetRequest struct {
	TweetID string `json:"tweet_id" binding:"required"`
}

type BookmarkTweetRequest struct {
	TweetID string `json:"tweet_id" binding:"required"`
}

type FollowUserRequest struct {
	FollowingUsername string `json:"followingUsername" binding:"required"`
}
