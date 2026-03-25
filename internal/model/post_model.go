package model

import "time"

type PostModel struct {
	ID        int64
	UserId    int64
	Title     string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}

type PostLikeModel struct {
	ID        int64
	PostId    int64
	UserId    int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PostwithUserModel struct {
	ID        int64
	UserId    int64
	Username  string
	Title     string
	Content   string
	LikeCount int64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
