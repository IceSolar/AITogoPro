package main

import (
	"go-tweets/internal/config"
	commentHandler "go-tweets/internal/handler/comment"
	postHandler "go-tweets/internal/handler/post"
	userHandler "go-tweets/internal/handler/user"
	commentRepo "go-tweets/internal/repository/comment"
	postRepo "go-tweets/internal/repository/post"
	userRepo "go-tweets/internal/repository/user"
	commentSrv "go-tweets/internal/service/comment"
	postSrv "go-tweets/internal/service/post"
	userSrv "go-tweets/internal/service/user"
	"go-tweets/pkg/internalsql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func main() {
	r := gin.Default()

	validator := validator.New()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := internalsql.ConnectMyAQL(cfg)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "it's works",
		})
	})

	user_repo := userRepo.NewRepository(db)
	user_srv := userSrv.NewService(cfg, user_repo)
	user_handler := userHandler.NewHandler(r, validator, user_srv)
	user_handler.RouteList(cfg.SecretJwtKey)

	post_repo := postRepo.NewRepository(db)
	comment_repo := commentRepo.NewCommentRepository(db)
	post_srv := postSrv.NewPostService(cfg, post_repo, comment_repo)
	post_handler := postHandler.NewHandler(r, validator, post_srv)
	post_handler.RouteList(cfg.SecretJwtKey)

	comment_srv := commentSrv.NewCommentService(cfg, validator, comment_repo, post_repo)
	comment_handler := commentHandler.NewCommentHandler(r, validator, comment_srv)
	comment_handler.RouteList(cfg.SecretJwtKey)

	r.Run(":" + cfg.Port)
}
