package post

import (
	"go-tweets/internal/dto"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UpdatePost godoc
// @Summary      Update a tweet
// @Description  Update an existing tweet/post owned by the authenticated user
// @Tags         tweets
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        post_id path int true "Post ID"
// @Param        request body dto.CreateOrUpdatePostReq true "Updated post content"
// @Success      200 {object} dto.CreateOrUpdatePostRep
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /tweets/{post_id}/update [put]
func (h *Handler) UpdatePost(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.CreateOrUpdatePostReq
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
	postIdStr := c.Param("post_id")
	postID, err := strconv.ParseInt(postIdStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	statusCode, err := h.postSrv.UpdatePost(ctx, &req, postID, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}

	c.JSON(statusCode, dto.CreateOrUpdatePostRep{
		ID: postID,
	})
}
