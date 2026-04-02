package member

import (
	"errors"
	"go-tweets/internal/dto"
	"go-tweets/pkg/jwt"
	"net/http"
	"strings"

	"go-tweets/internal/service/member"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api       *gin.Engine
	validate  *validator.Validate
	memberSrv member.IMemberService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, memberSrv member.IMemberService) *Handler {
	return &Handler{
		api:       api,
		validate:  validate,
		memberSrv: memberSrv,
	}
}

func (h *Handler) RouteList(secretJwtKey string) {
	group := h.api.Group("/business/v1/member")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)

	refreshGroup := group.Group("/", memberAuthRefreshMiddleware(secretJwtKey))
	refreshGroup.POST("/refresh", h.RefreshToken)
}

// Register godoc
// @Summary      Member register
// @Description  Register a new C-end member account
// @Tags         member
// @Accept       json
// @Produce      json
// @Param        request body dto.MemberRegisterRequest true "Register request"
// @Success      201 {object} dto.MemberRegisterResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /business/v1/member/register [post]
func (h *Handler) Register(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.MemberRegisterRequest
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	id, statusCode, err := h.memberSrv.Register(ctx, &req)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	c.JSON(statusCode, dto.MemberRegisterResponse{ID: id})
}

// Login godoc
// @Summary      Member login
// @Description  Login with cellphone and password
// @Tags         member
// @Accept       json
// @Produce      json
// @Param        request body dto.MemberLoginRequest true "Login request"
// @Success      200 {object} dto.MemberLoginResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Router       /business/v1/member/login [post]
func (h *Handler) Login(c *gin.Context) {
	var (
		ctx = c.Request.Context()
		req dto.MemberLoginRequest
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, refreshToken, statusCode, err := h.memberSrv.Login(ctx, &req)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	c.JSON(statusCode, dto.MemberLoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
	})
}

// RefreshToken godoc
// @Summary      Refresh member token
// @Description  Exchange refresh token for new JWT and refresh token
// @Tags         member
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer token"
// @Param        request body dto.RefreshTokenRequest true "Refresh token request"
// @Success      200 {object} dto.RefreshTokenResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Router       /business/v1/member/refresh [post]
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
	token, refreshToken, statusCode, err := h.memberSrv.RefreshToken(ctx, &req, userId)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	c.JSON(statusCode, dto.RefreshTokenResponse{
		Token:        token,
		RefreshToken: refreshToken,
	})
}

// memberAuthRefreshMiddleware member 专用中间件，支持 Bearer 前缀
func memberAuthRefreshMiddleware(secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerToken := c.Request.Header.Get("Authorization")
		headerToken = strings.TrimPrefix(headerToken, "Bearer ")
		headerToken = strings.TrimSpace(headerToken)
		if headerToken == "" {
			c.AbortWithError(http.StatusUnauthorized, errors.New("missing token"))
			return
		}

		userId, userName, err := jwt.ValidateToken(headerToken, secretKey, false)
		if err != nil {
			c.AbortWithError(http.StatusUnauthorized, errors.New("invalid token"))
			return
		}
		c.Set("userId", userId)
		c.Set("userName", userName)
		c.Next()
	}
}
