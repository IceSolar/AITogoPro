package post

import (
	"context"
	"go-tweets/internal/dto"
	"math"
	"net/http"
)

func (s *postService) GetAllPost(ctx context.Context, param *dto.GetAllPostsReq) (*dto.GetAllPostsResp, int, error) {
	// 获取所有tweet总数
	totalPost, err := s.postRepo.TotalPosts(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	// 获取所有的post 关联用户表 postslike表数据
	offset := (param.Page - 1) * param.Limit
	posts, err := s.postRepo.GetAllPosts(ctx, param, int(offset))
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	//获取所有的评论 关联到所有tweets
	postIds := make([]int64, len(posts))
	for _, post := range posts {
		postIds = append(postIds, post.ID)
	}
	comments, err := s.commentRepo.GetCommentsByPostIds(ctx, postIds)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	//基于所有posts中的key mapping 所有comments
	commentsMap := make(map[int64][]dto.Comment)
	for _, comment := range comments {
		commentsMap[comment.PostId] = append(commentsMap[comment.PostId], dto.Comment{
			ID:        comment.ID,
			Username:  comment.Username,
			Content:   comment.Content,
			LikeCount: comment.LikeCount,
			CreatedAt: comment.CreatedAt,
			UpdatedAt: comment.UpdatedAt,
		})
	}

	//mapping response
	var data []dto.DetailPostResp
	for _, post := range posts {
		comments := commentsMap[post.ID]
		if comments == nil {
			comments = []dto.Comment{}
		}

		data = append(data, dto.DetailPostResp{
			ID:        post.ID,
			Username:  post.Username,
			Title:     post.Title,
			Content:   post.Content,
			LikeCount: post.LikeCount,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		})
	}

	totalPage := int64(math.Ceil(float64(totalPost) / float64(param.Limit)))

	result := dto.GetAllPostsResp{
		Limit:       param.Limit,
		CurrentPage: param.Page,
		TotalPage:   totalPage,
		Data:        data,
	}

	return &result, http.StatusOK, nil
}
