package post

import (
	"go-tweets/internal/dto"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetAllPost godoc
// @Summary      List all tweets
// @Description  Get a paginated list of all tweets (no auth required)
// @Tags         tweets
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        limit query int false "Items per page" default(5)
// @Success      200 {object} dto.GetAllPostsResp
// @Failure      500 {object} dto.MessageResponse
// @Router       /tweets/ [get]
func (h *Handler) GetAllPost(c *gin.Context) {
	ctx := c.Request.Context()

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "5")

	page, _ := strconv.ParseInt(pageStr, 10, 64)
	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	param := dto.GetAllPostsReq{
		Page:  page,
		Limit: limit,
	}

	rt, statusCode, err := h.postSrv.GetAllPost(ctx, &param)
	if err != nil {
		c.JSON(statusCode, gin.H{
			"error message": err.Error(),
		})
		return
	}
	c.JSON(statusCode, rt)
}
