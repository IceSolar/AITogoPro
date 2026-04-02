package image

import (
	"context"
	"fmt"
	"net/http"

	"github.com/minio/minio-go/v7"
)

func (s *imageService) GetImage(ctx context.Context, objectKey string) (*minio.Object, string, int64, int, error) {
	info, err := s.client.StatObject(ctx, s.bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		return nil, "", 0, http.StatusNotFound, fmt.Errorf("file not found: %w", err)
	}

	obj, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", 0, http.StatusInternalServerError, fmt.Errorf("failed to get file: %w", err)
	}

	return obj, info.ContentType, info.Size, http.StatusOK, nil
}
