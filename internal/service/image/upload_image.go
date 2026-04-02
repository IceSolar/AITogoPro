package image

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go-tweets/internal/dto"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

var imageTypes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
}

const maxUploadSize = 10 << 20 // 10MB

func (s *imageService) UploadImage(ctx context.Context, file *multipart.FileHeader) (*dto.UploadImageResponse, int, error) {
	if file.Size > maxUploadSize {
		return nil, http.StatusBadRequest, fmt.Errorf("file too large, max size is %d bytes", maxUploadSize)
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	contentType, ok := imageTypes[ext]
	if !ok {
		return nil, http.StatusBadRequest, fmt.Errorf("unsupported image type: %s", ext)
	}

	src, err := file.Open()
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	objectKey := fmt.Sprintf("uploads/%s/%s%s",
		time.Now().Format("2006/01/02"),
		uuid.New().String(),
		ext,
	)

	_, err = s.client.PutObject(ctx, s.bucket, objectKey, src, file.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to upload file: %w", err)
	}

	return &dto.UploadImageResponse{
		ObjectKey: objectKey,
		Size:      file.Size,
	}, http.StatusCreated, nil
}

func (s *imageService) UploadImages(ctx context.Context, files []*multipart.FileHeader) (*dto.UploadImagesResponse, int, error) {
	if len(files) == 0 {
		return nil, http.StatusBadRequest, fmt.Errorf("at least one file is required")
	}

	results := make([]dto.UploadImageResponse, 0, len(files))
	for _, file := range files {
		resp, statusCode, err := s.UploadImage(ctx, file)
		if err != nil {
			return nil, statusCode, fmt.Errorf("failed to upload %s: %w", file.Filename, err)
		}
		results = append(results, *resp)
	}

	return &dto.UploadImagesResponse{
		Total:  len(results),
		Images: results,
	}, http.StatusCreated, nil
}
