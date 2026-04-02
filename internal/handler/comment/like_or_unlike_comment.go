package comment

import (
	"go-tweets/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// LikeOrUnlikeComment godoc
// @Summary      Like or unlike a comment
// @Description  Toggle like on a comment for the authenticated user
// @Tags         comments
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body dto.CommentLikeOrDislikeReq true "Comment ID to like/unlike"
// @Success      200 {object} dto.MessageResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /comment/action [post]
func (h *Handler) LikeOrUnlikeComment(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.CommentLikeOrDislikeReq
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	userId := c.GetInt64("userId")

	statusCode, err := h.commentSrv.LikeOrDislikeComment(ctx, req.CommentId, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}

	c.JSON(statusCode, gin.H{"message": "success LikeOrUnlikeComment"})
}
