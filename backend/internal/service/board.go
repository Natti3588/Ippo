package service

import (
	"context"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type BoardRepository interface {
	ListTopics(ctx context.Context) ([]domain.Topic, error)
	ListPosts(ctx context.Context, sort domain.SortOrder, viewerID string, limit, offset int32) ([]domain.PostSummary, error)
	CountPosts(ctx context.Context) (int64, error)
	CountPostsByTopic(ctx context.Context, topicID string) (int64, error)
	GetTopic(ctx context.Context, slug string) (domain.Topic, error)
	GetPost(ctx context.Context, postID, viewerID string) (domain.Post, error)
	GetPostAuthor(ctx context.Context, postID string) (string, error)
	ListPostsByTopic(ctx context.Context, topicID string, sort domain.SortOrder, viewerID string, limit, offset int32) ([]domain.PostSummary, error)
	CreatePost(ctx context.Context, topicID, authorID, title, body string) (domain.Post, error)
	DeletePost(ctx context.Context, postID, authorID string) error
	UpdatePost(ctx context.Context, postID, authorID, title, body string) (domain.Post, error)
	CreateLike(ctx context.Context, postID, authorID string) error
	DeleteLike(ctx context.Context, postID, authorID string) error
	CountCommentsByPost(ctx context.Context, postID string) (int64, error)
	ListCommentsByPost(ctx context.Context, postID string, limit, offset int32) ([]domain.Comment, error)
	GetComment(ctx context.Context, commentID string) (domain.Comment, error)
	CreateComment(ctx context.Context, postID, authorID, body string) (domain.Comment, error)
	UpdateComment(ctx context.Context, commentID, authorID, body string) (domain.Comment, error)
	DeleteComment(ctx context.Context, commentID, authorID string) error
}

// 長さは文字数で数える（DB の CHECK 制約が CHAR_LENGTH() のため）。
// 本文上限 15000 は utf8mb4 × 4バイトで TEXT(65,535バイト) に収まる値。
const (
	minPostBodyChars  = 1
	maxPostBodyChars  = 15000
	minPostTitleChars = 1
	maxPostTitleChars = 100
)

type BoardService struct {
	repo BoardRepository
}

// PageSize は一覧1ページの件数。
const PageSize int32 = 10

// ListLimit はページに分けない一覧で返す件数の上限。
const ListLimit int32 = 100

func NewBoardService(repo BoardRepository) *BoardService {
	return &BoardService{repo: repo}
}

func totalPages(count int64) int32 {
	pages := (count + int64(PageSize) - 1) / int64(PageSize)
	if pages < 1 {
		return 1
	}
	return int32(pages)
}

// validatePage はページ番号を検証し、1未満であれば domain.InvalidInputError を返す。
func validatePage(page int32) error {
	if page < 1 {
		return &domain.InvalidInputError{Detail: "ページ番号の指定が不正です"}
	}
	return nil
}

// ListTopics はトピック一覧を返す。
func (s *BoardService) ListTopics(ctx context.Context) ([]domain.Topic, error) {
	return s.repo.ListTopics(ctx)
}

// ListPostsByTopic は投稿一覧をトピックで絞り返す。
func (s *BoardService) ListPostsByTopic(ctx context.Context, slug string, sort domain.SortOrder, viewerID string, page int32) (domain.PostPage, error) {
	if err := validatePage(page); err != nil {
		return domain.PostPage{}, err
	}

	topic, err := s.repo.GetTopic(ctx, slug)
	if err != nil {
		return domain.PostPage{}, err
	}

	count, err := s.repo.CountPostsByTopic(ctx, topic.Id)
	if err != nil {
		return domain.PostPage{}, err
	}

	total := totalPages(count)

	if page > total {
		return domain.PostPage{TotalPages: total}, nil
	}

	rows, err := s.repo.ListPostsByTopic(ctx, topic.Id, sort, viewerID, PageSize, (page-1)*PageSize)
	if err != nil {
		return domain.PostPage{}, err
	}
	for i := range rows {
		rows[i].Topic = topic
	}

	return domain.PostPage{Items: rows, TotalPages: total}, nil
}

// ListPosts は投稿一覧をトピックで絞らずに返す。
func (s *BoardService) ListPosts(ctx context.Context, sort domain.SortOrder, viewerID string, page int32) (domain.PostPage, error) {
	if err := validatePage(page); err != nil {
		return domain.PostPage{}, err
	}

	count, err := s.repo.CountPosts(ctx)
	if err != nil {
		return domain.PostPage{}, err
	}

	total := totalPages(count)

	if page > total {
		return domain.PostPage{TotalPages: total}, nil
	}

	rows, err := s.repo.ListPosts(ctx, sort, viewerID, PageSize, (page-1)*PageSize)
	if err != nil {
		return domain.PostPage{}, err
	}

	return domain.PostPage{Items: rows, TotalPages: total}, nil
}

// GetPost は投稿を1件返す。検証する入力が無いため、そのまま委譲する。
func (s *BoardService) GetPost(ctx context.Context, postID, viewerID string) (domain.Post, error) {
	return s.repo.GetPost(ctx, postID, viewerID)
}

// validatePost は投稿のタイトルと本文の文字数を検証し、
// 既定の範囲外であれば domain.InvalidInputError を返す。
func validatePost(title, body string) error {
	if n := utf8.RuneCountInString(title); n < minPostTitleChars || n > maxPostTitleChars {
		return &domain.InvalidInputError{
			Detail: "タイトルは1文字以上100文字以内にしてください",
		}
	}
	n := utf8.RuneCountInString(body)
	if n < minPostBodyChars || n > maxPostBodyChars {
		return &domain.InvalidInputError{
			Detail: "本文は1文字以上15000文字以内にしてください",
		}
	}
	return nil
}

// CreatePost は投稿を作成する。
func (s *BoardService) CreatePost(ctx context.Context, slug string, user domain.User, title, body string) (domain.Post, error) {
	if err := validatePost(title, body); err != nil {
		return domain.Post{}, err
	}

	topic, err := s.repo.GetTopic(ctx, slug)
	if err != nil {
		return domain.Post{}, err
	}

	post, err := s.repo.CreatePost(ctx, topic.Id, user.Id, title, body)
	if err != nil {
		return domain.Post{}, err
	}

	post.AuthorName = user.DisplayName
	post.Topic = topic
	return post, nil
}

// checkPostAuthor は編集や削除の前に、投稿を書いた本人かどうかを確認する。
// 存在しなければ domain.ErrNotFound、他人なら domain.ErrForbidden。
func (s *BoardService) checkPostAuthor(ctx context.Context, postID, userID string) error {
	authorID, err := s.repo.GetPostAuthor(ctx, postID)
	if err != nil {
		return err
	}
	if authorID != userID {
		return domain.ErrForbidden
	}
	return nil
}

func (s *BoardService) UpdatePost(ctx context.Context, postID string, user domain.User, title, body string) (domain.Post, error) {
	if err := validatePost(title, body); err != nil {
		return domain.Post{}, err
	}

	if err := s.checkPostAuthor(ctx, postID, user.Id); err != nil {
		return domain.Post{}, err
	}

	return s.repo.UpdatePost(ctx, postID, user.Id, title, body)
}

// Like は指定の投稿のいいねを追加する。
func (s *BoardService) Like(ctx context.Context, postID, userID string) error {
	return s.repo.CreateLike(ctx, postID, userID)
}

// Unlike は指定の投稿のいいねを削除する。
func (s *BoardService) Unlike(ctx context.Context, postID, userID string) error {
	return s.repo.DeleteLike(ctx, postID, userID)
}

// DeletePost は自分が書いた投稿を削除する。
func (s *BoardService) DeletePost(ctx context.Context, postID, userID string) error {
	if err := s.checkPostAuthor(ctx, postID, userID); err != nil {
		return err
	}
	return s.repo.DeletePost(ctx, postID, userID)
}
