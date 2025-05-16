package entities

import "github.com/google/uuid"

type Like struct {
	LikeID  uuid.UUID
	TweetID uuid.UUID
	LikedBy uuid.UUID
}

type Bookmark struct {
	BookmarkID   uuid.UUID
	TweetID      uuid.UUID
	BookmarkedBy uuid.UUID
}
