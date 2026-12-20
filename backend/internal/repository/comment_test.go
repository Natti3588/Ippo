package repository

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/database"
	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
	"github.com/google/uuid"
)

func TestCommentsMySQL(t *testing.T) {
	raw := os.Getenv("IPPO_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set IPPO_TEST_DATABASE_URL to run against a migrated MySQL database")
	}
	dsn, err := database.AppDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	repo := &BoardRepository{q: sqlcgen.New(tx)}
	svc := service.NewBoardService(repo)

	createUser := func(name string) string {
		t.Helper()
		id := uuid.New()
		if err := repo.q.CreateUser(ctx, sqlcgen.CreateUserParams{
			ID: id[:], DisplayName: name, Email: id.String() + "@example.invalid", PasswordHash: "unused",
		}); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	owner, writer := createUser("Owner"), createUser("Writer")
	topic, err := repo.GetTopic(ctx, "study-method")
	if err != nil {
		t.Fatal(err)
	}
	post, err := repo.CreatePost(ctx, topic.Id, owner, "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := repo.CountCommentsByPost(ctx, post.Id); err != nil || n != 0 {
		t.Fatalf("new post: count=%d err=%v", n, err)
	}
	for _, id := range []string{owner, writer} {
		if err := repo.CreateLike(ctx, post.Id, id); err != nil {
			t.Fatal(err)
		}
	}
	var ids []string
	for _, id := range []string{writer, owner, writer} {
		c, err := svc.CreateComment(ctx, post.Id, id, "  test 😀  ")
		if err != nil || c.PostID != post.Id || c.AuthorID != id || c.UpdatedAt != nil || c.Body != "test 😀" {
			t.Fatalf("create: %+v err=%v", c, err)
		}
		ids = append(ids, c.Id)
	}
	got, err := repo.GetPost(ctx, post.Id, "")
	if err != nil || got.CommentCount != 3 || got.LikeCount != 2 {
		t.Fatalf("detail: comments=%d likes=%d err=%v", got.CommentCount, got.LikeCount, err)
	}
	for _, sort := range []domain.SortOrder{domain.SortNewest, domain.SortOldest, domain.SortPopular} {
		checkCommentCounts(t, svc, post.Id, "", sort)
		checkCommentCounts(t, svc, post.Id, topic.Slug, sort)
	}

	if _, err := svc.UpdateComment(ctx, ids[0], owner, "blocked"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("owner: %v", err)
	}
	for range 2 {
		c, err := svc.UpdateComment(ctx, ids[0], writer, "edited")
		if err != nil || c.UpdatedAt == nil || c.Body != "edited" {
			t.Fatalf("edit: %+v err=%v", c, err)
		}
	}
	page, err := svc.ListComments(ctx, post.Id, 1)
	if err != nil || len(page.Items) != 3 || page.Items[0].Id != ids[0] || page.Items[0].AuthorName != "Writer" {
		t.Fatalf("list: %+v err=%v", page, err)
	}
	for i := 3; i < 11; i++ {
		c, err := svc.CreateComment(ctx, post.Id, writer, "next")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.Id)
	}
	last, err := svc.ListComments(ctx, post.Id, 2)
	if err != nil || last.TotalCount != 11 || last.TotalPages != 2 || len(last.Items) != 1 || last.Items[0].Id != ids[10] {
		t.Fatalf("last page: %+v err=%v", last, err)
	}
	if err := svc.DeleteComment(ctx, ids[0], writer); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetComment(ctx, ids[0]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted comment: %v", err)
	}
	last, err = svc.ListComments(ctx, post.Id, 2)
	if err != nil || last.TotalCount != 10 || last.TotalPages != 1 || len(last.Items) != 0 {
		t.Fatalf("after delete: %+v err=%v", last, err)
	}
	if err := repo.DeletePost(ctx, post.Id, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetComment(ctx, ids[1]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cascade: %v", err)
	}
	if _, err := svc.ListComments(ctx, post.Id, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted post: %v", err)
	}
	if _, err := svc.CreateComment(ctx, post.Id, writer, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing parent: %v", err)
	}
}

func checkCommentCounts(t *testing.T, svc *service.BoardService, postID, slug string, sort domain.SortOrder) {
	t.Helper()
	for page := int32(1); ; page++ {
		var result domain.PostPage
		var err error
		if slug == "" {
			result, err = svc.ListPosts(t.Context(), sort, "", page)
		} else {
			result, err = svc.ListPostsByTopic(t.Context(), slug, sort, "", page)
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range result.Items {
			if p.Id == postID {
				if p.CommentCount != 3 || p.LikeCount != 2 {
					t.Fatalf("%s %s: comments=%d likes=%d", slug, sort, p.CommentCount, p.LikeCount)
				}
				return
			}
		}
		if page >= result.TotalPages {
			t.Fatalf("%s %s: post missing", slug, sort)
		}
	}
}
