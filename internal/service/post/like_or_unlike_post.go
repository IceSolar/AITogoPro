package post

import (
	"context"
	"errors"
	"go-tweets/internal/model"
	"net/http"
	"time"
)

func (s *postService) LikeOrUnlikePost(ctx context.Context, postId, userId int64) (int, error) {
	// 检查推文是否存在
	postExists, err := s.postRepo.GetPostById(ctx, postId)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if postExists == nil {
		return http.StatusNotFound, errors.New("tweet not found")
	}
	// 检查用户是否已经点赞
	isLiked, err := s.postRepo.IsUserAlreadyLikePost(ctx, postId, userId)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if isLiked {
		// 如果用户已经点赞，删除点赞记录
		err = s.postRepo.DeleteLikePost(ctx, postId, userId)
		if err != nil {
			return http.StatusInternalServerError, err
		}
	} else {
		now := time.Now()
		// 如果用户没有点赞，创建点赞记录
		err = s.postRepo.StoreLikePost(ctx, &model.PostLikeModel{
			PostId:    postId,
			UserId:    userId,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return http.StatusInternalServerError, err
		}
	}

	return http.StatusOK, nil
}
