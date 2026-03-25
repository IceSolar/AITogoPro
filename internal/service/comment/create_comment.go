package comment

import (
	"context"
	"errors"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"net/http"
	"time"
)

func (s *commentService) CreateComment(ctx context.Context, req *dto.StoreCommentReq, userID int64) (int, error) {
	postExist, err := s.postRepo.GetPostById(ctx, req.PostId)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if postExist == nil {
		return http.StatusNotFound, errors.New("post not found")
	}
	now := time.Now()
	err = s.commentRepo.StoreComment(ctx, &model.CommentModel{
		PostId:    req.PostId,
		UserId:    userID,
		Content:   req.Content,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}
