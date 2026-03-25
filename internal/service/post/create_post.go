package post

import (
	"context"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"net/http"
	"time"
)

func (s *postService) CreatePost(ctx context.Context, req *dto.CreateOrUpdatePostReq, userId int64) (int64, int, error) {
	now := time.Now()
	insertId, err := s.postRepo.StorePost(ctx, &model.PostModel{
		UserId:    userId,
		Title:     req.Title,
		Content:   req.Content,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}
	return insertId, http.StatusCreated, nil
}
