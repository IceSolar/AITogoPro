package post

import (
	"context"
	"fmt"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
)

func (r *postRepository) GetAllPosts(ctx context.Context, param *dto.GetAllPostsReq, offset int) ([]model.PostwithUserModel, error) {
	query := `SELECT p.id,p.title,p.content,p.user_id,p.created_at,p.updated_at,u.username,COUNT(pl.id) FROM posts as p
join users as u on u.id=p.user_id
left join post_likes as pl on pl.post_id=p.id
where p.deleted_at IS NULL
GROUP BY p.id,p.title,p.content,p.user_id,p.created_at,p.updated_at,u.username
ORDER BY p.created_at DESC
LIMIT ?
OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, param.Limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]model.PostwithUserModel, 0)
	for rows.Next() {
		var data model.PostwithUserModel
		err := rows.Scan(&data.ID, &data.Title, &data.Content, &data.UserId, &data.CreatedAt, &data.UpdatedAt, &data.Username, &data.LikeCount)
		if err != nil {
			return nil, err
		}
		fmt.Println("---get-all-posts: print scan data-->", data)
		results = append(results, model.PostwithUserModel{
			ID:        data.ID,
			Title:     data.Title,
			Content:   data.Content,
			UserId:    data.UserId,
			CreatedAt: data.CreatedAt,
			UpdatedAt: data.UpdatedAt,
			Username:  data.Username,
			LikeCount: data.LikeCount,
		})
	}
	return results, nil
}
