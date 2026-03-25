package comment

import (
	"database/sql"
	"go-tweets/internal/model"

	"golang.org/x/net/context"
)

type ICommentRepository interface {
	StoreComment(ctx context.Context, comment *model.CommentModel) error
	DetailComment(ctx context.Context, CommentId int64) (*model.CommentModel, error)
	IsUserAlreadyLikedComment(ctx context.Context, CommentId, userID int64) (bool, error)
	DeleteCommentLike(ctx context.Context, CommentId, userID int64) error
	StoreLikeComment(ctx context.Context, like *model.CommentLikeModel) error
	GetCommentsByPostIds(ctx context.Context, postIds []int64) ([]model.CommentModel, error)
}

type commentRespory struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) ICommentRepository {
	return &commentRespory{
		db: db,
	}
}
