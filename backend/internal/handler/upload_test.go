package handler

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/postimage"
	"github.com/Natti3588/Ippo/backend/internal/service"
	"github.com/Natti3588/Ippo/backend/internal/storage"
	"github.com/aws/aws-sdk-go-v2/aws"
)

type uploadClient func(*http.Request) (*http.Response, error)

func (f uploadClient) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestUploadsCreate(t *testing.T) {
	var storedPath string
	var putStatus int
	client := uploadClient(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPut || req.Header.Get("Content-Type") != "image/jpeg" {
			t.Fatalf("unexpected S3 request: %s %s", req.Method, req.Header.Get("Content-Type"))
		}
		storedPath = req.URL.Path
		rec := httptest.NewRecorder()
		rec.WriteHeader(putStatus)
		return rec.Result(), nil
	})
	store := storage.NewS3Store(aws.Config{
		Region: "ap-northeast-1", Credentials: aws.AnonymousCredentials{},
		HTTPClient: client, RetryMaxAttempts: 1,
	}, "test-uploads")
	uploads := NewUploadHandler(service.NewUploadService(store), slog.New(slog.DiscardHandler))
	server := NewServer(nil, nil, uploads, nil, nil, nil)
	router := LimitBody(api.HandlerWithOptions(server, api.StdHTTPServerOptions{BaseURL: "/api"}))

	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&b, image.NewGray(image.Rect(0, 0, 600, 600))); err != nil {
		t.Fatal(err)
	}
	input := b.Bytes()
	if len(input) <= maxRequestBodyBytes {
		t.Fatal("expected a PNG larger than the default request limit")
	}

	tests := []struct {
		name     string
		data     []byte
		mime     string
		auth     bool
		s3Status int
		status   int
	}{
		{"anonymous", input, "image/png", false, 0, 401},
		{"empty", nil, "image/png", true, 0, 400},
		{"wrong type", input, "image/jpeg", true, 0, 415},
		{"too large", make([]byte, postimage.MaxInputBytes+1), "image/png", true, 0, 413},
		{"S3 denied", input, "image/png", true, 403, 500},
		{"S3 unavailable", input, "image/png", true, 503, 503},
		{"created", input, "image/png", true, 200, 201},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storedPath, putStatus = "", tt.s3Status
			req := httptest.NewRequest(http.MethodPost, "/api/uploads", bytes.NewReader(tt.data))
			req.Header.Set("Content-Type", tt.mime)
			req.ContentLength = -1
			if tt.auth {
				req = req.WithContext(withUser(req.Context(), domain.User{}))
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tt.status || (storedPath != "") != (tt.s3Status != 0) {
				t.Fatalf("status %d, S3 path %q, body %s", rec.Code, storedPath, rec.Body)
			}
			if rec.Code != http.StatusCreated {
				if rec.Header().Get("Content-Type") != "application/problem+json" {
					t.Fatalf("unexpected error response: %v", rec.Header())
				}
				return
			}
			var result map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 1 || result["path"] != storedPath || !strings.HasPrefix(storedPath, "/uploads/") {
				t.Fatalf("response %v, S3 path %q", result, storedPath)
			}
		})
	}
}
