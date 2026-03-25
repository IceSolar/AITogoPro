package comment

import (
	"go-tweets/internal/model"

	"golang.org/x/net/context"
)

func (r *commentRespory) StoreComment(ctx context.Context, comment *model.CommentModel) error {
	query := `
	INSERT INTO comments (post_id, user_id, content,created_at,updated_at)
	VALUES (?, ?, ?,?,?)
	`
	_, err := r.db.ExecContext(ctx, query, comment.PostId, comment.UserId, comment.Content, comment.CreatedAt, comment.UpdatedAt)
	return err
}
