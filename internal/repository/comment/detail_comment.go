package comment

import (
	"database/sql"
	"errors"
	"go-tweets/internal/model"

	"golang.org/x/net/context"
)

func (r *commentRespory) DetailComment(ctx context.Context, CommentId int64) (*model.CommentModel, error) {
	query := `
		SELECT * FROM comments WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, query, CommentId)
	var comment model.CommentModel
	err := row.Scan(
		&comment.ID,
		&comment.PostId,
		&comment.UserId,
		&comment.Content,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("comment not found")
		}
		return nil, err
	}
	return &comment, nil
}
