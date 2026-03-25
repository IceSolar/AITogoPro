package model

import "time"

type (
	CommentModel struct {
		ID        int64
		PostId    int64
		UserId    int64
		Username  string
		Content   string
		LikeCount int64
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	CommentLikeModel struct {
		ID        int64
		CommentId int64
		UserId    int64
		CreatedAt time.Time
		UpdatedAt time.Time
	}
)
