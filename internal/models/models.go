package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string    `json:"id"`
	Handle    string    `json:"handle"`
	Email     string    `json:"email,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Post struct {
	ID          string    `json:"id"`
	AuthorID    string    `json:"author_id"`
	AuthorHandle string   `json:"author_handle,omitempty"`
	Kind        string    `json:"kind"` // "image", "video", "text"
	Caption     string    `json:"caption"`
	MediaURL    string    `json:"media_url,omitempty"`
	DurationSec int      `json:"duration_sec,omitempty"` // for video
	CreatedAt   time.Time `json:"created_at"`
	// Aggregates (denormalized for feed scoring)
	ViewCount    int64 `json:"view_count"`
	LikeCount    int64 `json:"like_count"`
	CommentCount int64 `json:"comment_count"`
	ShareCount   int64 `json:"share_count"`
	TotalWatchSec int64 `json:"total_watch_sec,omitempty"` // sum of view durations
}

type EngagementType string

const (
	EngagementView    EngagementType = "view"
	EngagementLike    EngagementType = "like"
	EngagementComment EngagementType = "comment"
	EngagementShare   EngagementType = "share"
)

type Engagement struct {
	ID         string         `json:"id"`
	UserID     string         `json:"user_id"`
	PostID     string         `json:"post_id"`
	Type       EngagementType `json:"type"`
	WatchSec   int            `json:"watch_sec,omitempty"` // for view events
	CommentID  string         `json:"comment_id,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

// FeedItem is a post with a computed score for ranking.
type FeedItem struct {
	Post  Post   `json:"post"`
	Score float64 `json:"score,omitempty"`
}
