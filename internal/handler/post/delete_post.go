package post

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DeletePost godoc
// @Summary      Delete a tweet
// @Description  Soft-delete a tweet/post owned by the authenticated user
// @Tags         tweets
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        post_id path int true "Post ID"
// @Success      200 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /tweets/{post_id}/delete [delete]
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
