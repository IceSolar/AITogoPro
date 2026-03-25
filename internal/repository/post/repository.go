package post

import (
	"context"
	"database/sql"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"time"
)

type IPostRepository interface {
	StorePost(ctx context.Context, model *model.PostModel) (int64, error)
	GetPostById(ctx context.Context, postId int64) (*model.PostwithUserModel, error)
	UpdatePost(ctx context.Context, model *model.PostModel, postId int64) error
	SoftDeletePost(ctx context.Context, postId int64, t time.Time) error
	IsUserAlreadyLikePost(ctx context.Context, postId, userId int64) (bool, error)
	DeleteLikePost(ctx context.Context, postId, userId int64) error
	StoreLikePost(ctx context.Context, model *model.PostLikeModel) error
	TotalPosts(ctx context.Context) (int64, error)
	GetAllPosts(ctx context.Context, param *dto.GetAllPostsReq, offset int) ([]model.PostwithUserModel, error)
}

type postRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) IPostRepository {
	return &postRepository{db: db}
}
