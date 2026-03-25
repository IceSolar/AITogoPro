package post

import "context"

func (r *postRepository) DeleteLikePost(ctx context.Context, postId, userId int64) error {
	query := `DELETE FROM post_likes
	WHERE post_id = ?
	and user_id = ?`
	_, err := r.db.ExecContext(ctx, query, postId, userId)

	return err
}
