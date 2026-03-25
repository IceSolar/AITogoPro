package comment

import (
	"context"
	"errors"
	"go-tweets/internal/model"
	"net/http"
	"time"
)

func (s *commentService) LikeOrDislikeComment(ctx context.Context, CommentId, userID int64) (int, error) {
	// 校验评论是否存在
	commentExists, err := s.commentRepo.DetailComment(ctx, CommentId)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if commentExists == nil {
		return http.StatusNotFound, errors.New("comment not found")
	}

	isAlreadyLikedComment, err := s.commentRepo.IsUserAlreadyLikedComment(ctx, CommentId, userID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if isAlreadyLikedComment {
		del_err := s.commentRepo.DeleteCommentLike(ctx, CommentId, userID)
		if del_err != nil {
			return http.StatusInternalServerError, err
		}
	} else {
		now := time.Now()
		err := s.commentRepo.StoreLikeComment(ctx, &model.CommentLikeModel{
			CommentId: CommentId,
			UserId:    userID,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return http.StatusInternalServerError, err
		}
	}
	return http.StatusOK, nil
}
