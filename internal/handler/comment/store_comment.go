package comment

import (
	"go-tweets/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateComment godoc
// @Summary      Create a comment
// @Description  Add a comment to a tweet for the authenticated user
// @Tags         comments
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        request body dto.StoreCommentReq true "Comment content"
// @Success      201 {object} dto.MessageResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /comment/ [post]
func (h *Handler) CreateComment(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.StoreCommentReq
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

	statusCode, err := h.commentSrv.CreateComment(ctx, &req, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}

	c.JSON(statusCode, gin.H{"message": "comment created"})
}
