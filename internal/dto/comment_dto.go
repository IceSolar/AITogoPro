package dto

import "time"

type (
	StoreCommentReq struct {
		PostId  int64  `json:"post_id" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
)

type (
	CommentLikeOrDislikeReq struct {
		CommentId int64 `json:"comment_id" validate:"required"`
	}
)

type (
	Comment struct {
		ID        int64     `json:"id"`
		Username  string    `json:"username"`
		Content   string    `json:"content"`
		LikeCount int64     `json:"like_count"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}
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
