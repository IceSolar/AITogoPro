// @title goTweets API
// @version 1.0
// @description REST API for tweets/posts with JWT authentication.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

package main

import (
	"go-tweets/internal/config"
	businessHandler "go-tweets/internal/handler/business"
	commentHandler "go-tweets/internal/handler/comment"
	imageHandler "go-tweets/internal/handler/image"
	postHandler "go-tweets/internal/handler/post"
	userHandler "go-tweets/internal/handler/user"
	commentRepo "go-tweets/internal/repository/comment"
	postRepo "go-tweets/internal/repository/post"
	userRepo "go-tweets/internal/repository/user"
	commentSrv "go-tweets/internal/service/comment"
	imageSrv "go-tweets/internal/service/image"
	postSrv "go-tweets/internal/service/post"
	userSrv "go-tweets/internal/service/user"
	internalGorm "go-tweets/pkg/internalgorm"
	"go-tweets/pkg/internalsql"
	internalStorage "go-tweets/pkg/internalstorage"
	"go-tweets/pkg/snowflake"
	"log"
	"net/http"

	_ "go-tweets/docs"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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

	ymlCfg, err := config.LoadYamlConfig()
	if err != nil {
		log.Fatalf("failed to load yaml config: %v", err)
	}

	s3Client, err := internalStorage.NewS3Client(&ymlCfg.Storage)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}

	image_service := imageSrv.NewImageService(ymlCfg.Storage.Bucket, s3Client)
	image_handler := imageHandler.NewHandler(r, image_service)
	image_handler.RouteList(cfg.SecretJwtKey)

	dbMap, err := internalGorm.NewDBMap(ymlCfg)
	if err != nil {
		log.Fatalf("failed to init gorm: %v", err)
	}

	if err := snowflake.Init(1); err != nil {
		log.Fatalf("failed to init snowflake: %v", err)
	}

	business_handler := businessHandler.NewHandler(r, dbMap, validator, cfg)
	business_handler.RouteList(cfg.SecretJwtKey)

	r.Run(":" + cfg.Port)
}
