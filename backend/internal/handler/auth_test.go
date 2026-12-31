package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type authStore struct {
	service.AuthRepository
	hash string
}

func (s *authStore) FindUserByEmail(context.Context, string) (domain.User, error) {
	return domain.User{PasswordHash: s.hash}, nil
}

// blockLogin は同じ IP アドレスから10回失敗したあと、elapsed がたってから11回目を送る。
// 別の IP アドレスからのログインが止まらないことも確かめる。
func blockLogin(t *testing.T, elapsed time.Duration) *httptest.ResponseRecorder {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	limiter := service.NewLoginLimiter(func() time.Time { return now })
	svc := service.NewAuthService(&authStore{hash: string(hash)}, limiter)
	h := NewAuthHandler(svc, slog.New(slog.DiscardHandler), true)

	login := func(ip string) *httptest.ResponseRecorder {
		body := strings.NewReader(`{"email":"a@example.com","password":"wrong-password"}`)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
		req.Header.Set("X-Forwarded-For", ip+", 130.176.0.1")
		h.AuthLogin(rec, req)
		return rec
	}
	for i := range 10 {
		if rec := login("198.51.100.7"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%d 回目: status = %d, want 401", i+1, rec.Code)
		}
	}

	now = now.Add(elapsed)
	if rec := login("198.51.100.8"); rec.Code != http.StatusUnauthorized {
		t.Errorf("別の IP アドレス: status = %d, want 401", rec.Code)
	}
	return login("198.51.100.7")
}

func TestAuthLoginTooManyRequests(t *testing.T) {
	tests := []struct {
		name       string
		elapsed    time.Duration
		retryAfter string
		detail     string
	}{
		{"上限に達した直後", 0, "180", "ログインの失敗が続いたため、一時的に受け付けていません。3分後にもう一度お試しください"},
		{"残りが1秒未満なら切り上げる", 3*time.Minute - 500*time.Millisecond, "1", "ログインの失敗が続いたため、一時的に受け付けていません。1分後にもう一度お試しください"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := blockLogin(t, tt.elapsed)

			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("status = %d, want 429", rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q", got)
			}
			if got := rec.Header().Get("Retry-After"); got != tt.retryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.retryAfter)
			}
			var problem api.ProblemDetails
			if err := json.NewDecoder(rec.Body).Decode(&problem); err != nil {
				t.Fatal(err)
			}
			if problem.Detail != tt.detail {
				t.Errorf("detail = %q, want %q", problem.Detail, tt.detail)
			}
		})
	}
}
