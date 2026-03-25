package post

import (
	"context"
	"errors"
	"go-tweets/internal/model"
)

func (r *postRepository) UpdatePost(ctx context.Context, model *model.PostModel, postId int64) error {
	query := `update posts set title=?,content=?,updated_at=? where id=?`
	rt, err := r.db.ExecContext(ctx, query, model.Title, model.Content, model.UpdatedAt, postId)
	if err != nil {
		return err
	}
	rowAffected, _ := rt.RowsAffected()
	if rowAffected == 0 {
		return errors.New("no rows affected")
	}
	return nil
}
