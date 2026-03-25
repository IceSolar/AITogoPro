package comment

import (
	"database/sql"
	"fmt"
	"go-tweets/internal/model"
	"strings"

	"golang.org/x/net/context"
)

func (r *commentRespory) GetCommentsByPostIds(ctx context.Context, postIds []int64) ([]model.CommentModel, error) {
	if len(postIds) == 0 {
		return []model.CommentModel{}, nil
	}

	placeholders := make([]string, len(postIds))
	args := make([]interface{}, len(postIds))
	for i, id := range postIds {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`SELECT c.id,c.post_id,c.user_id,u.username,c.content,c.created_at,c.updated_at,COUNT(cl.id) as like_count
	FROM comments as c
	JOIN users as u on u.id=c.user_id
	LEFT JOIN comment_likes as cl on cl.comment_id=c.id
	WHERE c.post_id IN (%s)
	GROUP BY c.id,c.post_id,c.user_id,u.username,c.content,c.created_at,c.updated_at
	ORDER BY like_count DESC`, strings.Join(placeholders, ","))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return []model.CommentModel{}, nil
		}
		return []model.CommentModel{}, err
	}
	result := make([]model.CommentModel, 0)
	for rows.Next() {
		var data model.CommentModel
		err = rows.Scan(&data.ID, &data.PostId, &data.UserId, &data.Username, &data.Content, &data.CreatedAt, &data.UpdatedAt, &data.LikeCount)
		if err != nil {
			return []model.CommentModel{}, err
		}
		result = append(result, model.CommentModel{
			ID:        data.ID,
			PostId:    data.PostId,
			UserId:    data.UserId,
			Username:  data.Username,
			Content:   data.Content,
			LikeCount: data.LikeCount,
			CreatedAt: data.CreatedAt,
			UpdatedAt: data.UpdatedAt,
		})
	}

	return result, nil
}
