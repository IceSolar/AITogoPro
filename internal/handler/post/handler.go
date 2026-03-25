package post

import (
	"go-tweets/internal/middleware"
	"go-tweets/internal/service/post"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	api      *gin.Engine
	validate *validator.Validate
	postSrv  post.IPostService
}

func NewHandler(api *gin.Engine, validate *validator.Validate, postSrv post.IPostService) *Handler {
	return &Handler{api: api, validate: validate, postSrv: postSrv}
}

func (h *Handler) RouteList(secretJwtKey string) {
	rouetAuth := h.api.Group("/tweets")
	rouetAuth.Use(middleware.AuthMiddleware(secretJwtKey))
	rouetAuth.POST("/", h.CreatePost)
	rouetAuth.PUT("/:post_id/update", h.UpdatePost)
	rouetAuth.DELETE("/:post_id/delete", h.DeletePost)
	rouetAuth.POST("/action", h.LikeOrUnlikePost)

	routhWithoutAuth := h.api.Group("/tweets")
	routhWithoutAuth.GET("/:post_id/detail", h.DetailPost)
	routhWithoutAuth.GET("/", h.GetAllPost)
}
