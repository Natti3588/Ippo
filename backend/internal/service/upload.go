package service

import (
	"context"
	"fmt"

	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/postimage"
	"github.com/google/uuid"
)

type ImageStore interface {
	PutJPEG(ctx context.Context, key string, data []byte) error
}

type UploadService struct {
	store ImageStore
}

func NewUploadService(store ImageStore) *UploadService {
	return &UploadService{store: store}
}

func (s *UploadService) Upload(ctx context.Context, data []byte, contentType string) (string, error) {
	if s.store == nil {
		return "", domain.ErrUploadUnavailable
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	jpeg, err := postimage.ToJPEG(data, contentType)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	key := "uploads/" + uuid.NewString() + ".jpg"
	if err := s.store.PutJPEG(ctx, key, jpeg); err != nil {
		return "", fmt.Errorf("put image: %w", err)
	}
	return "/" + key, nil
}
