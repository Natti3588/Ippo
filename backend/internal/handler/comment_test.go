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
)

const (
	postIDForComments = "01933530-2e50-77e1-8389-5393b667c1aa"
	commentIDForTest  = "01933532-0e70-7f93-9b5f-0d9801e51d94"
	commentsPath      = "/api/posts/" + postIDForComments + "/comments"
	commentPath       = "/api/comments/" + commentIDForTest
)

type commentStore struct {
	service.BoardRepository
	item domain.Comment
}

func (s *commentStore) CountCommentsByPost(_ context.Context, postID string) (int64, error) {
	if postID != postIDForComments {
		return 0, domain.ErrNotFound
	}
	if s.item.Id == "" {
		return 0, nil
	}
	return 1, nil
}

func (s *commentStore) ListCommentsByPost(context.Context, string, int32, int32) ([]domain.Comment, error) {
	return []domain.Comment{s.item}, nil
}

func (s *commentStore) CreateComment(_ context.Context, postID, userID, body string) (domain.Comment, error) {
	if postID != postIDForComments {
		return domain.Comment{}, domain.ErrNotFound
	}
	s.item = domain.Comment{Id: commentIDForTest, PostID: postID, AuthorID: userID, AuthorName: "A", Body: body, CreatedAt: time.Now()}
	return s.item, nil
}

func (s *commentStore) GetComment(_ context.Context, id string) (domain.Comment, error) {
	if s.item.Id != id {
		return domain.Comment{}, domain.ErrNotFound
	}
	return s.item, nil
}

func (s *commentStore) UpdateComment(_ context.Context, id, userID, body string) (domain.Comment, error) {
	now := time.Now()
	s.item.Body = body
	s.item.UpdatedAt = &now
	return s.item, nil
}

func (s *commentStore) DeleteComment(context.Context, string, string) error {
	s.item = domain.Comment{}
	return nil
}

func commentRouter(repo service.BoardRepository) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	board := NewBoardHandler(service.NewBoardService(repo), logger)
	return LimitBody(api.HandlerWithOptions(NewServer(board, nil, nil, nil, nil, nil), api.StdHTTPServerOptions{
		BaseURL: "/api", ErrorHandlerFunc: ParamErrorHandler(logger),
	}))
}

func commentRequest(t *testing.T, router http.Handler, method, path, userID, body string, want int) []byte {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if userID != "" {
		req = req.WithContext(withUser(req.Context(), domain.User{Id: userID}))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, rec.Code, want, rec.Body.String())
	}
	if want >= 400 {
		var p api.ProblemDetails
		if rec.Header().Get("Content-Type") != "application/problem+json" || json.Unmarshal(rec.Body.Bytes(), &p) != nil || int(p.Status) != want || p.Detail == "" {
			t.Fatalf("invalid problem: %s", rec.Body.String())
		}
	} else if want == 204 {
		if rec.Body.Len() != 0 {
			t.Fatal("204 has a body")
		}
	} else if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("content type: %s", rec.Header().Get("Content-Type"))
	}
	return rec.Body.Bytes()
}

func TestCommentRoutes(t *testing.T) {
	repo := &commentStore{}
	router := commentRouter(repo)
	read := func(userID, query string) api.CommentPage {
		raw := commentRequest(t, router, "GET", commentsPath+query, userID, "", 200)
		var page api.CommentPage
		if err := json.Unmarshal(raw, &page); err != nil || page.Items == nil || strings.Contains(string(raw), "authorId") {
			t.Fatalf("invalid page: %s", raw)
		}
		return page
	}
	if p := read("", ""); len(p.Items) != 0 || p.TotalCount != 0 || p.TotalPages != 1 {
		t.Fatalf("empty: %+v", p)
	}
	raw := commentRequest(t, router, "POST", commentsPath, "writer", `{"body":"  hello  ","authorId":"other"}`, 201)
	var created api.Comment
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	if !created.IsMine || repo.item.AuthorID != "writer" || created.AuthorName != "A" {
		t.Fatalf("author: %+v", repo.item)
	}
	if created.Body != "hello" || created.PostId.String() != postIDForComments ||
		created.Id.String() != commentIDForTest || created.CreatedAt.IsZero() || strings.Contains(string(raw), "updatedAt") {
		t.Fatalf("create: %s", raw)
	}
	for _, viewer := range []string{"", "writer", "other"} {
		page := read(viewer, "")
		if page.TotalCount != 1 || page.TotalPages != 1 || len(page.Items) != 1 || page.Items[0].IsMine != (viewer == "writer") {
			t.Fatalf("viewer=%q page=%+v", viewer, page)
		}
	}
	if p := read("", "?page=2"); len(p.Items) != 0 || p.TotalCount != 1 || p.TotalPages != 1 {
		t.Fatalf("out of range: %+v", p)
	}
	commentRequest(t, router, "PUT", commentPath, "other", `{"body":"no","authorId":"writer"}`, 403)
	commentRequest(t, router, "DELETE", commentPath, "other", "", 403)
	raw = commentRequest(t, router, "PUT", commentPath, "writer", `{"body":"  updated "}`, 200)
	var edited api.Comment
	if err := json.Unmarshal(raw, &edited); err != nil || edited.Body != "updated" || edited.UpdatedAt == nil || !edited.IsMine {
		t.Fatalf("update: %s", raw)
	}
	commentRequest(t, router, "DELETE", commentPath, "writer", "", 204)
	commentRequest(t, router, "DELETE", commentPath, "writer", "", 404)
	commentRequest(t, router, "PUT", commentPath, "writer", `{"body":"test"}`, 404)
	if p := read("", ""); len(p.Items) != 0 || p.TotalCount != 0 {
		t.Fatalf("after delete: %+v", p)
	}
}

func TestCommentErrors(t *testing.T) {
	router := commentRouter(&commentStore{})
	missing := "/api/posts/" + commentIDForTest + "/comments"
	commentRequest(t, router, "GET", missing, "", "", 404)
	commentRequest(t, router, "POST", missing, "writer", `{"body":"ok"}`, 404)
	commentRequest(t, router, "DELETE", commentPath, "", "", 401)
	commentRequest(t, router, "DELETE", "/api/comments/invalid", "writer", "", 400)
	for _, page := range []string{"0", "-1", "abc"} {
		commentRequest(t, router, "GET", commentsPath+"?page="+page, "", "", 400)
	}
	routes := []struct {
		method, path string
		status       int
	}{
		{"POST", commentsPath, 201},
		{"PUT", commentPath, 200},
	}

	for _, route := range routes {
		commentRequest(t, router, route.method, route.path, "", "{", 401)
		for _, body := range []string{"{", "{}", `{"body":"　 "}`, `{"body":"ok"}{}`, `{"body":"` + strings.Repeat("😀", 501) + `"}`} {
			commentRequest(t, router, route.method, route.path, "writer", body, 400)
		}
		payload := `{"body":"ok"}`
		atLimit := payload + strings.Repeat(" ", maxRequestBodyBytes-len(payload))
		commentRequest(t, router, route.method, route.path, "writer", atLimit, route.status)
		commentRequest(t, router, route.method, route.path, "writer", atLimit+" ", 413)
	}
}

func TestPostCommentCounts(t *testing.T) {
	post, err := toAPIPost(domain.Post{Id: postIDForComments, CommentCount: 3, LikeCount: 2}, "")
	if err != nil || post.CommentCount != 3 || post.LikeCount != 2 {
		t.Fatalf("post=%+v err=%v", post, err)
	}
	summary, err := toAPIPostSummary(domain.PostSummary{Id: postIDForComments, CommentCount: 3, LikeCount: 2}, "")
	if err != nil || summary.CommentCount != 3 || summary.LikeCount != 2 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
}
