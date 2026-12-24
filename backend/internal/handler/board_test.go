package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

func TestPostRequestLimits(t *testing.T) {
	board := NewBoardHandler(service.NewBoardService(nil), slog.New(slog.DiscardHandler))
	server := NewServer(board, nil, nil, nil, nil, nil)
	router := LimitBody(api.HandlerWithOptions(server, api.StdHTTPServerOptions{BaseURL: "/api"}))

	// 上限ちょうどなら、容量チェックを通過して本文の文字数エラーになる。
	longPost := `{"title":"title","body":"` + strings.Repeat("あ", 15001) + `"}`
	atLimit := longPost + strings.Repeat(" ", maxRequestBodyBytes-len(longPost))
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/topics/test/posts"},
		{http.MethodPut, "/api/posts/9d94ddc0-02b5-43f1-96fc-80d3bd01c11c"},
	} {
		for _, tc := range []struct {
			name   string
			body   string
			status int
			detail string
		}{
			{"文字数超過", longPost, 400, "本文は1文字以上15000文字以内にしてください"},
			{"容量上限ちょうど", atLimit, 400, "本文は1文字以上15000文字以内にしてください"},
			{"容量を1バイト超過", atLimit + " ", 413, "投稿データの容量が上限を超えています"},
			{"本文だけで容量超過", `{"title":"title","body":"` + strings.Repeat("a", maxRequestBodyBytes) + `"}`, 413, "投稿データの容量が上限を超えています"},
			{"不正なJSON", "{", 400, "リクエストの形式が不正です"},
		} {
			t.Run(route.method+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(route.method, route.path, strings.NewReader(tc.body))
				if len(tc.body) == maxRequestBodyBytes+1 {
					req.ContentLength = -1 // Content-Length がなくても読み取り時に判定する。
				}
				req = req.WithContext(withUser(req.Context(), domain.User{}))
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)

				if rec.Code != tc.status || rec.Header().Get("Content-Type") != "application/problem+json" {
					t.Fatalf("status = %d, headers = %v", rec.Code, rec.Header())
				}
				var got api.ProblemDetails
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if int(got.Status) != tc.status || got.Detail != tc.detail {
					t.Errorf("problem = %+v, want %d %q", got, tc.status, tc.detail)
				}
			})
		}
	}
}
