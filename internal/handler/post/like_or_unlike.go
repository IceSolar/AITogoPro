package post

import (
	"go-tweets/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) LikeOrUnlikePost(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.LikeOrUnlikePostReq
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

	statusCode, err := h.postSrv.LikeOrUnlikePost(ctx, req.PostId, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}

	c.JSON(statusCode, gin.H{"message": "success LikeOrUnlikePost"})
}
