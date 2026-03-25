package post

import "context"

func (r *postRepository) TotalPosts(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(id) FROM posts WHERE deleted_at is NULL`

	rt := r.db.QueryRowContext(ctx, query)
	var total int64
	err := rt.Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}
