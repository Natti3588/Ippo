package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type commentRepo struct {
	BoardRepository
	count         int64
	limit, offset int32
	comment       domain.Comment
}

func (r *commentRepo) CountCommentsByPost(context.Context, string) (int64, error) {
	return r.count, nil
}

func (r *commentRepo) ListCommentsByPost(_ context.Context, postID string, limit, offset int32) ([]domain.Comment, error) {
	r.limit, r.offset = limit, offset
	return []domain.Comment{{PostID: postID}}, nil
}

func (r *commentRepo) CreateComment(_ context.Context, postID, authorID, body string) (domain.Comment, error) {
	r.comment = domain.Comment{Id: "id", PostID: postID, AuthorID: authorID, Body: body}
	return r.comment, nil
}

func (r *commentRepo) GetComment(_ context.Context, id string) (domain.Comment, error) {
	if id != r.comment.Id {
		return domain.Comment{}, domain.ErrNotFound
	}
	return r.comment, nil
}

func (r *commentRepo) UpdateComment(_ context.Context, id, authorID, body string) (domain.Comment, error) {
	r.comment.Body = body
	return r.comment, nil
}

func (r *commentRepo) DeleteComment(context.Context, string, string) error {
	r.comment = domain.Comment{}
	return nil
}

func TestListCommentsPaging(t *testing.T) {
	for _, tc := range []struct {
		count                      int64
		page, pages, limit, offset int32
	}{
		{0, 1, 1, 0, 0},
		{10, 1, 1, 10, 0},
		{11, 2, 2, 10, 10},
		{11, 3, 2, 0, 0},
		{11, 2147483647, 2, 0, 0},
	} {
		repo := &commentRepo{count: tc.count}
		got, err := NewBoardService(repo).ListComments(t.Context(), "post", tc.page)
		if err != nil || got.TotalCount != int32(tc.count) || got.TotalPages != tc.pages || repo.limit != tc.limit || repo.offset != tc.offset {
			t.Errorf("count=%d page=%d: got %+v, limit=%d offset=%d err=%v", tc.count, tc.page, got, repo.limit, repo.offset, err)
		}
		if tc.limit == 0 && len(got.Items) != 0 {
			t.Errorf("expected no items, got %+v", got.Items)
		}
	}
}

func TestCommentBody(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
	}{
		{"empty", "", ""},
		{"whitespace", "　 \t\n", ""},
		{"one", "  あ ", "あ"},
		{"newlines", "\n A\nB　", "A\nB"},
		{"max", "　" + strings.Repeat("😀", 500) + " ", strings.Repeat("😀", 500)},
		{"too long", strings.Repeat("あ", 501), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			repo := &commentRepo{comment: domain.Comment{Id: "id", AuthorID: "owner", Body: "before"}}
			s := NewBoardService(repo)
			created, createErr := s.CreateComment(ctx, "post", "owner", tc.body)
			updated, updateErr := s.UpdateComment(ctx, "id", "owner", tc.body)
			if tc.want == "" {
				if !errors.Is(createErr, domain.ErrInvalidInput) || !errors.Is(updateErr, domain.ErrInvalidInput) || repo.comment.Body != "before" {
					t.Fatalf("invalid body: create=%v update=%v stored=%q", createErr, updateErr, repo.comment.Body)
				}
				return
			}
			if createErr != nil || updateErr != nil || created.Body != tc.want || updated.Body != tc.want {
				t.Fatalf("create: %+v %v, update: %+v %v", created, createErr, updated, updateErr)
			}
		})
	}
}

func TestCommentAuthor(t *testing.T) {
	ctx := t.Context()
	original := domain.Comment{Id: "id", AuthorID: "writer", Body: "before"}
	repo := &commentRepo{comment: original}
	s := NewBoardService(repo)
	for _, tc := range []struct {
		id, user string
		want     error
	}{
		{"id", "post-owner", domain.ErrForbidden},
		{"id", "other", domain.ErrForbidden},
		{"missing", "writer", domain.ErrNotFound},
	} {
		_, updateErr := s.UpdateComment(ctx, tc.id, tc.user, "after")
		deleteErr := s.DeleteComment(ctx, tc.id, tc.user)
		if !errors.Is(updateErr, tc.want) || !errors.Is(deleteErr, tc.want) || repo.comment != original {
			t.Fatalf("%s: update=%v delete=%v stored=%+v", tc.user, updateErr, deleteErr, repo.comment)
		}
	}
	if _, err := s.UpdateComment(ctx, "id", "writer", "after"); err != nil || repo.comment.Body != "after" {
		t.Fatalf("update: %v stored=%+v", err, repo.comment)
	}
	if err := s.DeleteComment(ctx, "id", "writer"); err != nil || repo.comment.Id != "" {
		t.Fatalf("delete: %v stored=%+v", err, repo.comment)
	}
}
