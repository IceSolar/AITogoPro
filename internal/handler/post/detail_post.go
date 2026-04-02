package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DetailPost godoc
// @Summary      Get tweet detail
// @Description  Get a single tweet with its comments (no auth required)
// @Tags         tweets
// @Accept       json
// @Produce      json
// @Param        post_id path int true "Post ID"
// @Success      200 {object} dto.DetailPostResp
// @Failure      500 {object} dto.MessageResponse
// @Router       /tweets/{post_id}/detail [get]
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
