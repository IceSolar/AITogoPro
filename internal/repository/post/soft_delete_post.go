package post

import (
	"context"
	"errors"
	"time"
)

func (r *postRepository) SoftDeletePost(ctx context.Context, postId int64, t time.Time) error {
	query := `
		UPDATE posts
		SET deleted_at = ?
		WHERE id = ?
	`
	results, err := r.db.ExecContext(ctx, query, t, postId)
	if err != nil {
		return err
	}
	rowAffected, _ := results.RowsAffected()
	if rowAffected == 0 {
		return errors.New("nothing to updated")
	}
	return nil
}
