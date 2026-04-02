package business

import (
	"net/http"

	"go-tweets/internal/config"
	memberHandler "go-tweets/internal/handler/member"
	memberRepo "go-tweets/internal/repository/member"
	memberSrv "go-tweets/internal/service/member"
	internalGorm "go-tweets/pkg/internalgorm"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Handler 业务模块 Handler
type Handler struct {
	api      *gin.Engine
	dbMap    internalGorm.DBMap
	validate *validator.Validate
	cfg      *config.Config
}

// NewHandler 创建业务 Handler 实例
func NewHandler(api *gin.Engine, dbMap internalGorm.DBMap, validate *validator.Validate, cfg *config.Config) *Handler {
	return &Handler{
		api:      api,
		dbMap:    dbMap,
		validate: validate,
		cfg:      cfg,
	}
}

// RouteList 注册 /business/v1 路由组
func (h *Handler) RouteList(secretJwtKey string) {
	group := h.api.Group("/business/v1")

	group.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "business v1 ok"})
	})

	// C 端会员模块
	member_repo := memberRepo.NewRepository(h.dbMap["default"])
	member_srv := memberSrv.NewService(h.cfg, member_repo)
	member_handler := memberHandler.NewHandler(h.api, h.validate, member_srv)
	member_handler.RouteList(secretJwtKey)
}
