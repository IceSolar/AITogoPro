package image

import (
	"context"
	"go-tweets/internal/dto"
	"mime/multipart"

	"github.com/minio/minio-go/v7"
)

type IImageService interface {
	UploadImage(ctx context.Context, file *multipart.FileHeader) (*dto.UploadImageResponse, int, error)
	UploadImages(ctx context.Context, files []*multipart.FileHeader) (*dto.UploadImagesResponse, int, error)
	GetImage(ctx context.Context, objectKey string) (*minio.Object, string, int64, int, error)
}

type imageService struct {
	bucket string
	client *minio.Client
}

func NewImageService(bucket string, client *minio.Client) IImageService {
	return &imageService{
		bucket: bucket,
		client: client,
	}
}
