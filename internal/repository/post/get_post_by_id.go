package post

import (
	"context"
	"database/sql"
	"fmt"
	"go-tweets/internal/model"
)

func (r *postRepository) GetPostById(ctx context.Context, postId int64) (*model.PostwithUserModel, error) {
	query := `select p.id,p.user_id,p.title,p.content,p.created_at,p.updated_at,u.username,count(pl.id) as like_count
	from posts as p
	join users as u on p.user_id = u.id
	left join post_likes as pl on p.id = pl.post_id
	where p.id = ? 
	AND deleted_at is null
	GROUP BY p.id,p.user_id,p.title,p.content,p.created_at,p.updated_at,u.username`

	row := r.db.QueryRowContext(ctx, query, postId)
	fmt.Println("-repo---返回的row-->:%v,%T", row, row)
	var result model.PostwithUserModel
	err := row.Scan(&result.ID, &result.UserId, &result.Title, &result.Content, &result.CreatedAt, &result.UpdatedAt, &result.Username, &result.LikeCount)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	fmt.Println(&result)
	return &result, nil
}
