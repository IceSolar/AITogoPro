package comment

import (
	"context"
	"go-tweets/internal/config"
	"go-tweets/internal/dto"
	"go-tweets/internal/repository/comment"
	"go-tweets/internal/repository/post"

	"github.com/go-playground/validator/v10"
)

type ICommentService interface {
	CreateComment(ctx context.Context, req *dto.StoreCommentReq, userID int64) (int, error)
	LikeOrDislikeComment(ctx context.Context, CommentId, userID int64) (int, error)
}

type commentService struct {
	cfg         *config.Config
	validator   *validator.Validate
	commentRepo comment.ICommentRepository
	postRepo    post.IPostRepository
}

func NewCommentService(cfg *config.Config, validator *validator.Validate, commentRepo comment.ICommentRepository, postRepo post.IPostRepository) ICommentService {
	return &commentService{
		cfg:         cfg,
		validator:   validator,
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}
