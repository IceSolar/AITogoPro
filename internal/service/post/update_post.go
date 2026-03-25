package post

import (
	"context"
	"errors"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"net/http"
	"time"
)

func (s *postService) UpdatePost(ctx context.Context, req *dto.CreateOrUpdatePostReq, postId int64, userId int64) (int, error) {
	// 检查post是否存在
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
	// 更新post
	err = s.postRepo.UpdatePost(ctx, &model.PostModel{
		Title:     req.Title,
		Content:   req.Content,
		UpdatedAt: time.Now(),
	}, postId)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
