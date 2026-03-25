package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) DetailPost(c *gin.Context) {
	ctx := c.Request.Context()
	postIdstr := c.Param("post_id")
	postId, err := strconv.ParseInt(postIdstr, 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	rt, status, err := h.postSrv.DetailPost(ctx, postId)
	if err != nil {
		c.JSON(status, gin.H{"message": err.Error()})
		return
	}
	c.JSON(status, rt)
}
