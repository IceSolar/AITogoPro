package comment

import (
	"go-tweets/internal/model"

	"golang.org/x/net/context"
)

func (r *commentRespory) StoreLikeComment(ctx context.Context, model *model.CommentLikeModel) error {
	query := `INSERT INTO comment_likes (comment_id,user_id,created_at,updated_at) 
	VALUES (?,?,?,?)`
	_, err := r.db.ExecContext(ctx, query, model.CommentId, model.UserId, model.CreatedAt, model.UpdatedAt)

	return err
}
