package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) DeletePost(c *gin.Context) {
	var (
		ctx       = c.Request.Context()
		userId    = c.GetInt64("userId")
		postIdStr = c.Param("post_id")
	)
	postId, err := strconv.ParseInt(postIdStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	statusCode, err := h.postSrv.DeletePost(ctx, postId, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	c.JSON(statusCode, gin.H{"message": "successfully delete tweet"})
}
