package comment

import (
	"database/sql"

	"golang.org/x/net/context"
)

func (r *commentRespory) IsUserAlreadyLikedComment(ctx context.Context, CommentId, userID int64) (bool, error) {
	query := `SELECT id FROM comment_likes 
	WHERE comment_id = ? 
	AND user_id = ?
	`
	rt := r.db.QueryRowContext(ctx, query, CommentId, userID)
	var id int64
	err := rt.Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
