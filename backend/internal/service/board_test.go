package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type fakePagingRepository struct {
	BoardRepository
	posts        []domain.PostSummary
	count        int64
	countErr     error
	countTopicID string
	listCalled   bool
	limit        int32
	offset       int32
	topicID      string
}

func (r *fakePagingRepository) GetTopic(_ context.Context, _ string) (domain.Topic, error) {
	return domain.Topic{Id: "topic-id"}, nil
}

func (r *fakePagingRepository) CountPosts(_ context.Context) (int64, error) {
	return r.count, r.countErr
}

func (r *fakePagingRepository) CountPostsByTopic(_ context.Context, topicID string) (int64, error) {
	r.countTopicID = topicID
	return r.count, r.countErr
}

func (r *fakePagingRepository) ListPostsByTopic(_ context.Context, topicID string, _ domain.SortOrder, _ string, limit, offset int32) ([]domain.PostSummary, error) {
	r.listCalled = true
	r.topicID = topicID
	r.limit = limit
	r.offset = offset
	return r.posts, nil
}

func (r *fakePagingRepository) ListPosts(_ context.Context, _ domain.SortOrder, _ string, limit, offset int32) ([]domain.PostSummary, error) {
	r.listCalled = true
	r.limit = limit
	r.offset = offset
	return r.posts, nil
}

// pagingMethods は、トピック別とすべての一覧の両方に同じテストを当てるための表。
var pagingMethods = []struct {
	name        string
	call        func(s *BoardService, page int32) (domain.PostPage, error)
	wantTopicID string
}{
	{
		name: "ListPostsByTopic",
		call: func(s *BoardService, page int32) (domain.PostPage, error) {
			return s.ListPostsByTopic(context.Background(), "study-method", domain.SortPopular, "", page)
		},
		wantTopicID: "topic-id",
	},
	{
		name: "ListPosts",
		call: func(s *BoardService, page int32) (domain.PostPage, error) {
			return s.ListPosts(context.Background(), domain.SortPopular, "", page)
		},
		wantTopicID: "",
	},
}

func TestListPostsPaging(t *testing.T) {
	tests := []struct {
		name           string
		count          int64
		rows           int // 一覧のクエリが返す件数
		page           int32
		wantTotalPages int32
		wantListCalled bool
		wantOffset     int32
	}{
		{"0件でも1ページ目はある", 0, 0, 1, 1, true, 0},
		{"9件は1ページ", 9, 9, 1, 1, true, 0},
		{"10件ちょうどは1ページ", 10, 10, 1, 1, true, 0},
		{"11件は2ページ", 11, 10, 1, 2, true, 0},
		{"25件の3ページ目は20件飛ばす", 25, 5, 3, 3, true, 20},
		{"総ページ数を超えたら一覧を引かない", 25, 0, 4, 3, false, 0},
		{"0件の2ページ目も一覧を引かない", 0, 0, 2, 1, false, 0},
		{"とても大きなページ番号でもあふれない", 25, 0, 2147483647, 3, false, 0},
	}

	for _, m := range pagingMethods {
		for _, tt := range tests {
			t.Run(m.name+"/"+tt.name, func(t *testing.T) {
				posts := make([]domain.PostSummary, tt.rows)
				for i := range posts {
					posts[i].Id = strconv.Itoa(i)
				}
				repo := &fakePagingRepository{posts: posts, count: tt.count}

				got, err := m.call(NewBoardService(repo), tt.page)
				if err != nil {
					t.Fatalf("%s が失敗した: %v", m.name, err)
				}

				if got.TotalPages != tt.wantTotalPages {
					t.Errorf("TotalPages = %d, want %d", got.TotalPages, tt.wantTotalPages)
				}
				if repo.countTopicID != m.wantTopicID {
					t.Errorf("件数を数えたトピック = %q, want %q", repo.countTopicID, m.wantTopicID)
				}
				if repo.listCalled != tt.wantListCalled {
					t.Fatalf("一覧を引いたか = %v, want %v", repo.listCalled, tt.wantListCalled)
				}
				if !tt.wantListCalled {
					if len(got.Items) != 0 {
						t.Errorf("件数 = %d, want 0（範囲外のページ）", len(got.Items))
					}
					return
				}

				if len(got.Items) != tt.rows {
					t.Errorf("件数 = %d, want %d", len(got.Items), tt.rows)
				}
				if repo.offset != tt.wantOffset {
					t.Errorf("OFFSET = %d, want %d", repo.offset, tt.wantOffset)
				}
				if repo.limit != PageSize {
					t.Errorf("LIMIT = %d, want %d（先読みしない）", repo.limit, PageSize)
				}
				if repo.topicID != m.wantTopicID {
					t.Errorf("topicID = %q, want %q", repo.topicID, m.wantTopicID)
				}
			})
		}
	}
}

func TestListPostsPropagatesCountError(t *testing.T) {
	countErr := errors.New("数えられない")

	for _, m := range pagingMethods {
		t.Run(m.name, func(t *testing.T) {
			repo := &fakePagingRepository{countErr: countErr}

			_, err := m.call(NewBoardService(repo), 1)
			if !errors.Is(err, countErr) {
				t.Errorf("err = %v, want %v", err, countErr)
			}
			if repo.listCalled {
				t.Error("件数を数えられなかったのに、一覧を引いた")
			}
		})
	}
}

func TestListPostsByTopicFillsTopic(t *testing.T) {
	posts := make([]domain.PostSummary, 3)
	for i := range posts {
		posts[i].Id = strconv.Itoa(i)
	}
	repo := &fakePagingRepository{posts: posts, count: 3}

	svc := NewBoardService(repo)
	got, err := svc.ListPostsByTopic(context.Background(), "study-method", domain.SortPopular, "", 1)
	if err != nil {
		t.Fatalf("ListPostsByTopic が失敗した: %v", err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("件数 = %d, want %d", len(got.Items), 3)
	}

	for i := range got.Items {
		if got.Items[i].Topic.Id != "topic-id" {
			t.Errorf("Items[%d].Topic.Id = %q, want %q", i, got.Items[i].Topic.Id, "topic-id")
		}
	}
}

type fakeMissingTopicRepository struct {
	BoardRepository
}

func (r *fakeMissingTopicRepository) GetTopic(_ context.Context, _ string) (domain.Topic, error) {
	return domain.Topic{}, domain.ErrNotFound
}

func TestListPostsByTopicPropagatesNotFound(t *testing.T) {
	repo := &fakeMissingTopicRepository{}

	svc := NewBoardService(repo)
	_, err := svc.ListPostsByTopic(context.Background(), "no-such-topic", domain.SortPopular, "", 1)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want domain.ErrNotFound", err)
	}
}

type fakeCreatePostRepository struct {
	BoardRepository
	created bool
}

func (r *fakeCreatePostRepository) GetTopic(_ context.Context, _ string) (domain.Topic, error) {
	return domain.Topic{Id: "topic-id", Slug: "study-method", Name: "効率的な勉強法"}, nil
}

func (r *fakeCreatePostRepository) CreatePost(_ context.Context, _, _, title, body string) (domain.Post, error) {
	r.created = true
	return domain.Post{Id: "post-id", Title: title, Body: body}, nil
}

// 利用者にそのまま見せる文言。実装と1文字でも違えば落ちる。
const (
	titleDetail = "タイトルは1文字以上100文字以内にしてください"
	bodyDetail  = "本文は1文字以上15000文字以内にしてください"
)

func TestCreatePostValidation(t *testing.T) {
	tests := []struct {
		name       string
		title      string
		body       string
		wantDetail string
	}{
		{"最短", "あ", "い", ""},
		{"タイトルが上限ちょうど", strings.Repeat("あ", 100), "本文", ""},
		{"本文が上限ちょうど", "題", strings.Repeat("あ", 15000), ""},
		{"タイトルが空", "", "本文", titleDetail},
		{"タイトルが1文字超過", strings.Repeat("あ", 101), "本文", titleDetail},
		{"本文が空", "題", "", bodyDetail},
		{"本文が1文字超過", "題", strings.Repeat("あ", 15001), bodyDetail},
		// 両方不正なときの検査順序を確かめる。
		{"両方不正ならタイトルの側を返す", "", "", titleDetail},
		// 1コードポイントが複数バイトの文字でも、文字数で判定する。
		{"絵文字100個のタイトルは通る", strings.Repeat("👨", 100), "本文", ""},
		{"絵文字101個のタイトルは弾く", strings.Repeat("👨", 101), "本文", titleDetail},
	}

	user := domain.User{Id: "user-id", DisplayName: "テスト太郎"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCreatePostRepository{}

			svc := NewBoardService(repo)

			_, err := svc.CreatePost(context.Background(), "study-method", user, tt.title, tt.body)

			if tt.wantDetail == "" {
				if err != nil {
					t.Fatalf("成功するはずが失敗した: %v", err)
				}
				return
			}

			// エラーの種類に加え、利用者へ返す Detail も確認する。
			var invalid *domain.InvalidInputError
			if !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want *domain.InvalidInputError", err)
			}
			if invalid.Detail != tt.wantDetail {
				t.Errorf("Detail = %q, want %q", invalid.Detail, tt.wantDetail)
			}
			// 入力で弾いたら投稿を保存しない。
			if repo.created {
				t.Error("検証で弾いたのに CreatePost を呼んでいる")
			}
		})
	}
}

// リポジトリが返さない投稿者名とトピックを、サービスが補うことを確かめる。
func TestCreatePostFillsAuthorAndTopic(t *testing.T) {
	repo := &fakeCreatePostRepository{}
	user := domain.User{Id: "user-id", DisplayName: "テスト太郎"}

	svc := NewBoardService(repo)

	post, err := svc.CreatePost(context.Background(), "study-method", user, "はじめまして", "よろしくお願いします")
	if err != nil {
		t.Fatalf("CreatePost が失敗した: %v", err)
	}

	if post.AuthorName != "テスト太郎" {
		t.Errorf("AuthorName = %q, want %q", post.AuthorName, "テスト太郎")
	}
	if post.Topic.Slug != "study-method" {
		t.Errorf("Topic.Slug = %q, want %q", post.Topic.Slug, "study-method")
	}
	if post.Topic.Name != "効率的な勉強法" {
		t.Errorf("Topic.Name = %q, want %q", post.Topic.Name, "効率的な勉強法")
	}
}

// 編集の偽物。受け取った引数を残す。author は投稿を書いた人の ID。
type fakeUpdatePostRepository struct {
	BoardRepository
	author   string
	called   bool
	postID   string
	authorID string
	title    string
	body     string
}

func (r *fakeUpdatePostRepository) GetPostAuthor(_ context.Context, _ string) (string, error) {
	return r.author, nil
}

func (r *fakeUpdatePostRepository) UpdatePost(_ context.Context, postID, authorID, title, body string) (domain.Post, error) {
	r.called = true
	r.postID, r.authorID, r.title, r.body = postID, authorID, title, body
	return domain.Post{Id: postID, Title: title, Body: body}, nil
}

// 編集も作成と同じ決まりで弾くことを確かめる。
func TestUpdatePostValidation(t *testing.T) {
	tests := []struct {
		name       string
		title      string
		body       string
		wantDetail string
	}{
		{"タイトルが空", "", "本文", titleDetail},
		{"タイトルが1文字超過", strings.Repeat("あ", 101), "本文", titleDetail},
		{"本文が空", "題", "", bodyDetail},
		{"本文が1文字超過", "題", strings.Repeat("あ", 15001), bodyDetail},
		// 文字数を rune で数えていれば、日本語でも100文字まで通る。
		{"日本語100文字のタイトルは通る", strings.Repeat("あ", 100), "本文", ""},
	}

	user := domain.User{Id: "user-id", DisplayName: "テスト太郎"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUpdatePostRepository{author: "user-id"}

			svc := NewBoardService(repo)

			_, err := svc.UpdatePost(context.Background(), "post-id", user, tt.title, tt.body)

			if tt.wantDetail == "" {
				if err != nil {
					t.Fatalf("成功するはずが失敗した: %v", err)
				}
				if !repo.called {
					t.Error("入力が正しいのに UpdatePost を呼んでいない")
				}
				return
			}

			var invalid *domain.InvalidInputError
			if !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want *domain.InvalidInputError", err)
			}
			if invalid.Detail != tt.wantDetail {
				t.Errorf("Detail = %q, want %q", invalid.Detail, tt.wantDetail)
			}
			// 入力で弾いたら書き換えない。
			if repo.called {
				t.Error("検証で弾いたのに UpdatePost を呼んでいる")
			}
		})
	}
}

// 他人の投稿なら書き換えず、domain.ErrForbidden を返すことを確かめる。
func TestUpdatePostForbidden(t *testing.T) {
	repo := &fakeUpdatePostRepository{author: "other-id"}
	user := domain.User{Id: "user-id", DisplayName: "テスト太郎"}

	svc := NewBoardService(repo)

	_, err := svc.UpdatePost(context.Background(), "post-id", user, "題", "本文")

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want domain.ErrForbidden", err)
	}
	if repo.called {
		t.Error("他人の投稿なのに UpdatePost を呼んでいる")
	}
}

// 書いた人としてログイン中の利用者を渡し、タイトルと本文は手を加えずに渡すことを確かめる。
func TestUpdatePostPassesInput(t *testing.T) {
	repo := &fakeUpdatePostRepository{author: "user-id"}
	user := domain.User{Id: "user-id", DisplayName: "テスト太郎"}

	svc := NewBoardService(repo)

	post, err := svc.UpdatePost(context.Background(), "post-id", user, "直した題", "直した本文")
	if err != nil {
		t.Fatalf("UpdatePost が失敗した: %v", err)
	}

	if repo.postID != "post-id" {
		t.Errorf("postID = %q, want %q", repo.postID, "post-id")
	}
	if repo.authorID != "user-id" {
		t.Errorf("authorID = %q, want %q", repo.authorID, "user-id")
	}
	if repo.title != "直した題" {
		t.Errorf("title = %q, want %q", repo.title, "直した題")
	}
	if repo.body != "直した本文" {
		t.Errorf("body = %q, want %q", repo.body, "直した本文")
	}
	if post.Title != "直した題" {
		t.Errorf("post.Title = %q, want %q", post.Title, "直した題")
	}
}

// 削除の偽物。author は投稿を書いた人の ID、called は DeletePost が呼ばれたかどうか。
type fakeDeletePostRepository struct {
	BoardRepository
	author string
	called bool
}

func (r *fakeDeletePostRepository) GetPostAuthor(_ context.Context, _ string) (string, error) {
	return r.author, nil
}

func (r *fakeDeletePostRepository) DeletePost(_ context.Context, _, _ string) error {
	r.called = true
	return nil
}

// 他人の投稿なら削除せず、domain.ErrForbidden を返すことを確かめる。
func TestDeletePostForbidden(t *testing.T) {
	repo := &fakeDeletePostRepository{author: "other-id"}

	svc := NewBoardService(repo)

	err := svc.DeletePost(context.Background(), "post-id", "user-id")

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v, want domain.ErrForbidden", err)
	}
	if repo.called {
		t.Error("他人の投稿なのに DeletePost を呼んでいる")
	}
}
