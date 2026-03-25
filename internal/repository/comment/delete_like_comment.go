package comment

import "golang.org/x/net/context"

func (r *commentRespory) DeleteCommentLike(ctx context.Context, CommentId, userID int64) error {
	query := `DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?`
	_, err := r.db.ExecContext(ctx, query, CommentId, userID)
	if err != nil {
		return err
	}
	return nil
}
