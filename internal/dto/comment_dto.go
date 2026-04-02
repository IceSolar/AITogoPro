package dto

import "time"

type (
	// StoreCommentReq represents the payload for creating a comment
	StoreCommentReq struct {
		PostId  int64  `json:"post_id" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
)

type (
	// CommentLikeOrDislikeReq represents the payload for liking/unliking a comment
	CommentLikeOrDislikeReq struct {
		CommentId int64 `json:"comment_id" validate:"required"`
	}
)

type (
	// Comment represents a single comment on a tweet
	Comment struct {
		ID        int64     `json:"id"`
		Username  string    `json:"username"`
		Content   string    `json:"content"`
		LikeCount int64     `json:"like_count"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	// DetailPostResp represents a tweet with its comments
	DetailPostResp struct {
		ID        int64     `json:"id"`
		Username  string    `json:"username"`
		Title     string    `json:"title"`
		Content   string    `json:"content"`
		LikeCount int64     `json:"like_count"`
		Comments  []Comment `json:"comments"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
)
