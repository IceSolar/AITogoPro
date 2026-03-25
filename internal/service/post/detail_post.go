package post

import (
	"context"
	"errors"
	"fmt"
	"go-tweets/internal/dto"
	"net/http"
)

func (s *postService) DetailPost(ctx context.Context, postId int64) (*dto.DetailPostResp, int, error) {
	// g根据postId 查询post详情
	rt, err := s.postRepo.GetPostById(ctx, postId)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	if rt == nil {
		return nil, http.StatusNotFound, errors.New("tweet not found")
	}
	fmt.Println("--detail post返回--->", rt)
	postIds := []int64{postId}
	comments, err := s.commentRepo.GetCommentsByPostIds(ctx, postIds)
	fmt.Println("---detail post--comments->", comments)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	commentsMap := make([]dto.Comment, 0)
	for _, comment := range comments {
		commentsMap = append(commentsMap, dto.Comment{
			ID:        comment.ID,
			Username:  comment.Username,
			Content:   comment.Content,
			LikeCount: comment.LikeCount,
			CreatedAt: comment.CreatedAt,
			UpdatedAt: comment.UpdatedAt,
		})
	}

	return &dto.DetailPostResp{
		ID:        rt.ID,
		Username:  rt.Username,
		Title:     rt.Title,
		Content:   rt.Content,
		LikeCount: rt.LikeCount,
		Comments:  commentsMap,
		CreatedAt: rt.CreatedAt,
		UpdatedAt: rt.UpdatedAt,
	}, http.StatusOK, nil
}
