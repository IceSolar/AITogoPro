package image

import (
	"go-tweets/internal/middleware"
	imageSrv "go-tweets/internal/service/image"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	api      *gin.Engine
	imageSrv imageSrv.IImageService
}

func NewHandler(api *gin.Engine, imageSrv imageSrv.IImageService) *Handler {
	return &Handler{
		api:      api,
		imageSrv: imageSrv,
	}
}

func (h *Handler) RouteList(secretJwtKey string) {
	authGroup := h.api.Group("/images", middleware.AuthMiddleware(secretJwtKey))
	{
		authGroup.POST("/upload", h.UploadImage)
	}

	publicGroup := h.api.Group("/images")
	{
		publicGroup.GET("/:key", h.GetImage)
	}
}
