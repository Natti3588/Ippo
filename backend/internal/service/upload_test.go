package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"regexp"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/postimage"
)

type fakeImageStore struct {
	key  string
	data []byte
	err  error
}

func (s *fakeImageStore) PutJPEG(ctx context.Context, key string, data []byte) error {
	s.key, s.data = key, data
	return s.err
}

func uploadPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestUploadStoresJPEGAndReturnsPath(t *testing.T) {
	store := &fakeImageStore{}
	svc := NewUploadService(store)
	path, err := svc.Upload(t.Context(), uploadPNG(t), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^uploads/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.jpg$`).MatchString(store.key) {
		t.Fatalf("unexpected key: %q", store.key)
	}
	if path != "/"+store.key {
		t.Errorf("path = %q, key = %q", path, store.key)
	}
	if _, err := jpeg.Decode(bytes.NewReader(store.data)); err != nil {
		t.Fatalf("invalid stored JPEG: %v", err)
	}
}

func TestUploadFailure(t *testing.T) {
	input := uploadPNG(t)
	errStore := errors.New("put failed")
	tests := []struct {
		name  string
		store ImageStore
		want  error
	}{
		{"disabled", nil, domain.ErrUploadUnavailable},
		{"storage error", &fakeImageStore{err: errStore}, errStore},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, err := NewUploadService(tt.store).Upload(t.Context(), input, "image/png")
			if !errors.Is(err, tt.want) || path != "" {
				t.Errorf("got %q, %v; want empty path and %v", path, err, tt.want)
			}
		})
	}
}

func TestUploadSkipsStorage(t *testing.T) {
	store := &fakeImageStore{}
	svc := NewUploadService(store)
	input := uploadPNG(t)
	if _, err := svc.Upload(t.Context(), input, "image/jpeg"); !errors.Is(err, postimage.ErrUnsupportedType) {
		t.Fatalf("mismatched type: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := svc.Upload(ctx, input, "image/png"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled upload: %v", err)
	}
	if store.key != "" {
		t.Errorf("unexpected write: %q", store.key)
	}
}
