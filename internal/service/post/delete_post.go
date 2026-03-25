package post

import (
	"context"
	"errors"
	"net/http"
	"time"
)

func (s *postService) DeletePost(ctx context.Context, postId int64, userId int64) (int, error) {
	// 检查帖子是否存在
	postExists, err := s.postRepo.GetPostById(ctx, postId)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if postExists == nil {
		return http.StatusNotFound, errors.New("tweet not found")
	}

	if postExists.UserId != userId {
		return http.StatusNotFound, errors.New("tweet not found")
	}
	// 删除帖子
	err = s.postRepo.SoftDeletePost(ctx, postId, time.Now())
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
