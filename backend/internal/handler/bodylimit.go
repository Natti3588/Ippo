package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/postimage"
)

const (
	maxRequestBodyBytes = 256 << 10 // 256 KiB
	uploadReadTimeout   = 30 * time.Second
	uploadTimeout       = 45 * time.Second
)

func LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(maxRequestBodyBytes)
		if r.Method == http.MethodPost && r.URL.Path == "/api/uploads" {
			limit = postimage.MaxInputBytes
			now := time.Now()
			controller := http.NewResponseController(w)
			controller.SetReadDeadline(now.Add(uploadReadTimeout))
			controller.SetWriteDeadline(now.Add(uploadTimeout))
			ctx, cancel := context.WithDeadline(r.Context(), now.Add(uploadTimeout))
			defer cancel()
			r = r.WithContext(ctx)
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		next.ServeHTTP(w, r)
	})
}
