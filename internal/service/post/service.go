package post

import (
	"context"
	"go-tweets/internal/config"
	"go-tweets/internal/dto"
	"go-tweets/internal/repository/comment"
	"go-tweets/internal/repository/post"
)

type IPostService interface {
	CreatePost(ctx context.Context, req *dto.CreateOrUpdatePostReq, userId int64) (int64, int, error)
	UpdatePost(ctx context.Context, req *dto.CreateOrUpdatePostReq, postId int64, userId int64) (int, error)
	DeletePost(ctx context.Context, postId int64, userId int64) (int, error)
	LikeOrUnlikePost(ctx context.Context, postId, userId int64) (int, error)
	DetailPost(ctx context.Context, postId int64) (*dto.DetailPostResp, int, error)
	GetAllPost(ctx context.Context, param *dto.GetAllPostsReq) (*dto.GetAllPostsResp, int, error)
}

type postService struct {
	cfg         *config.Config
	postRepo    post.IPostRepository
	commentRepo comment.ICommentRepository
}

func NewPostService(cfg *config.Config, postRepo post.IPostRepository, commentRepo comment.ICommentRepository) IPostService {
	return &postService{cfg: cfg, postRepo: postRepo, commentRepo: commentRepo}
}
