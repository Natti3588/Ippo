package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

// ListComments は指定した投稿のコメント一覧をページ単位で返す。
// 最終ページを超えた場合は、総件数と総ページ数を保ったまま空の一覧を返す。
func (s *BoardService) ListComments(ctx context.Context, postID string, page int32) (domain.CommentPage, error) {
	if page < 1 {
		return domain.CommentPage{}, &domain.InvalidInputError{Detail: "ページ番号の指定が不正です"}
	}
	count, err := s.repo.CountCommentsByPost(ctx, postID)
	if err != nil {
		return domain.CommentPage{}, err
	}
	result := domain.CommentPage{TotalCount: int32(count), TotalPages: totalPages(count)}
	// totalPages は0件でも1を返すため、一覧取得を省くには件数も確認する。
	if count == 0 || page > result.TotalPages {
		return result, nil
	}
	result.Items, err = s.repo.ListCommentsByPost(ctx, postID, PageSize, (page-1)*PageSize)
	if err != nil {
		return domain.CommentPage{}, err
	}
	return result, nil
}

// normalizeCommentBody は前後の空白を取り除いたコメント本文を返す。
// 長さはUnicode コードポイント数で1〜500文字に収まるか検証する。
func normalizeCommentBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	// DB の CHAR_LENGTH と文字数の数え方をそろえるため、rune 単位で数える。
	if n := utf8.RuneCountInString(body); n < 1 || n > 500 {
		return "", &domain.InvalidInputError{Detail: "コメント本文は前後の空白を除き1文字以上500文字以内にしてください"}
	}
	return body, nil
}

// CreateComment は既存の投稿にログイン中のユーザーのコメントを追加する。
func (s *BoardService) CreateComment(ctx context.Context, postID, userID, body string) (domain.Comment, error) {
	body, err := normalizeCommentBody(body)
	if err != nil {
		return domain.Comment{}, err
	}
	return s.repo.CreateComment(ctx, postID, userID, body)
}

// checkCommentAuthor は編集や削除の前に、コメントを書いた本人かどうかを確認する。
// 存在しなければ domain.ErrNotFound、他人なら domain.ErrForbidden。
func (s *BoardService) checkCommentAuthor(ctx context.Context, commentID, userID string) error {
	// 更新・削除件数だけでは、コメントが存在しないのか、本人でないのかを区別できないため先に取得する。
	comment, err := s.repo.GetComment(ctx, commentID)
	if err != nil {
		return err
	}
	if comment.AuthorID != userID {
		return domain.ErrForbidden
	}
	return nil
}

// UpdateComment は自分が書いたコメントの本文を更新する。
func (s *BoardService) UpdateComment(ctx context.Context, commentID, userID, body string) (domain.Comment, error) {
	body, err := normalizeCommentBody(body)
	if err != nil {
		return domain.Comment{}, err
	}
	if err := s.checkCommentAuthor(ctx, commentID, userID); err != nil {
		return domain.Comment{}, err
	}
	return s.repo.UpdateComment(ctx, commentID, userID, body)
}

// DeleteComment は自分が書いたコメントを削除する。
// 親投稿の作成者であっても、他人のコメントは削除できない。
func (s *BoardService) DeleteComment(ctx context.Context, commentID, userID string) error {
	if err := s.checkCommentAuthor(ctx, commentID, userID); err != nil {
		return err
	}
	return s.repo.DeleteComment(ctx, commentID, userID)
}
