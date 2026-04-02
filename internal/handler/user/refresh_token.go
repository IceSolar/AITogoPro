package user

import (
	"go-tweets/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Exchange a valid refresh token for a new JWT and refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Access token (can be expired)"
// @Param        request body dto.RefreshTokenRequest true "Refresh token request"
// @Success      200 {object} dto.RefreshTokenResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Router       /auth/refresh [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.RefreshTokenRequest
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

	token, refreshToken, statusCode, err := h.userSrv.RefreshToken(ctx, &req, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}

	c.JSON(statusCode, dto.RefreshTokenResponse{
		Token:        token,
		RefreshToken: refreshToken,
	})
}
