package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type listCall struct {
	goalID, viewerID string
	limit, offset    int32
}

type fakeSearchRepo struct {
	fakeLearnerRepo
	count    int64
	countErr error
	findErr  error

	counted bool
	listed  []listCall
	// found は FindLearner に渡された ID を、渡された順に持つ。
	found [2]string
}

func (f *fakeSearchRepo) CountLearnersByGoal(context.Context, string, string) (int64, error) {
	f.counted = true
	return f.count, f.countErr
}

func (f *fakeSearchRepo) ListLearnersByGoal(_ context.Context, goalID, viewerID string, limit, offset int32) ([]domain.LearnerSummary, error) {
	f.listed = append(f.listed, listCall{goalID, viewerID, limit, offset})
	return []domain.LearnerSummary{{Id: "learner-1"}}, nil
}

func (f *fakeSearchRepo) FindLearner(_ context.Context, learnerID, viewerID string) (domain.LearnerProfile, error) {
	f.found = [2]string{learnerID, viewerID}
	if f.findErr != nil {
		return domain.LearnerProfile{}, f.findErr
	}
	return domain.LearnerProfile{Id: learnerID, DisplayName: "はな", Bio: "よろしく"}, nil
}

type fakeSummarizer struct {
	summary domain.StudySummary
	err     error
	gotID   string
}

func (f *fakeSummarizer) Summary(_ context.Context, userID string) (domain.StudySummary, error) {
	f.gotID = userID
	return f.summary, f.err
}

func TestSearchLearners(t *testing.T) {
	errDB := errors.New("db down")

	tests := []struct {
		name     string
		goal     string
		page     int32
		count    int64
		countErr error

		wantDetail  string
		wantErr     error
		wantCounted bool
		wantPages   int32
		wantCall    *listCall
	}{
		{name: "ページ番号が0", goal: "toeic", page: 0, wantDetail: "ページ番号の指定が不正です"},
		{name: "知らない目標", goal: "unknown", page: 1, wantDetail: "学習目標が見つかりません"},
		{name: "誰もいない", goal: "toeic", page: 1, wantCounted: true, wantPages: 1},
		{
			name: "2ページ目は11人目から", goal: "toeic", page: 2, count: 12,
			wantCounted: true, wantPages: 2,
			wantCall: &listCall{goalID: "id-toeic", viewerID: "viewer", limit: 10, offset: 10},
		},
		{name: "範囲外のページ", goal: "toeic", page: 3, count: 12, wantCounted: true, wantPages: 2},
		{name: "数を読めない", goal: "toeic", page: 1, countErr: errDB, wantErr: errDB, wantCounted: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeSearchRepo{count: tt.count, countErr: tt.countErr}
			got, err := NewLearnerService(repo, &fakeSummarizer{}).SearchLearners(t.Context(), "viewer", tt.goal, tt.page)

			if repo.counted != tt.wantCounted {
				t.Errorf("数を読んだ = %v, want %v", repo.counted, tt.wantCounted)
			}
			if tt.wantCall == nil && len(repo.listed) != 0 {
				t.Errorf("一覧を読んだ: %+v", repo.listed)
			}
			if tt.wantDetail != "" {
				invalid, ok := errors.AsType[*domain.InvalidInputError](err)
				if !ok || invalid.Detail != tt.wantDetail {
					t.Fatalf("err = %v, want InvalidInputError %q", err, tt.wantDetail)
				}
				return
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}

			if got.TotalPages != tt.wantPages {
				t.Errorf("TotalPages = %d, want %d", got.TotalPages, tt.wantPages)
			}
			if tt.wantCall == nil {
				if len(got.Items) != 0 {
					t.Errorf("Items = %+v, want 空", got.Items)
				}
				return
			}
			if len(repo.listed) != 1 || repo.listed[0] != *tt.wantCall || len(got.Items) != 1 {
				t.Errorf("一覧の読み方 = %+v, Items = %+v, want %+v", repo.listed, got.Items, *tt.wantCall)
			}
		})
	}
}

func TestLearnerProfile(t *testing.T) {
	t.Run("いない学習者", func(t *testing.T) {
		study := &fakeSummarizer{}
		repo := &fakeSearchRepo{findErr: domain.ErrNotFound}
		_, err := NewLearnerService(repo, study).Profile(t.Context(), "viewer", "learner-1")
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("err = %v, want %v", err, domain.ErrNotFound)
		}
		if study.gotID != "" {
			t.Fatal("いない学習者の学習の記録を読んだ")
		}
	})

	t.Run("学習の記録の値を入れる", func(t *testing.T) {
		study := &fakeSummarizer{summary: domain.StudySummary{CurrentStreak: 3, LongestStreak: 5, TotalDays: 10}}
		repo := &fakeSearchRepo{}
		got, err := NewLearnerService(repo, study).Profile(t.Context(), "viewer", "learner-1")
		if err != nil {
			t.Fatal(err)
		}
		if study.gotID != "learner-1" || got.Id != "learner-1" || got.Bio != "よろしく" || got.CurrentStreak != 3 || got.TotalDays != 10 {
			t.Fatalf("Summary に渡した ID = %q, プロフィール = %+v", study.gotID, got)
		}
		if want := [2]string{"learner-1", "viewer"}; repo.found != want {
			t.Fatalf("FindLearner に渡した ID = %v, want %v", repo.found, want)
		}
	})

	t.Run("学習の記録を読めない", func(t *testing.T) {
		errDB := errors.New("db down")
		_, err := NewLearnerService(&fakeSearchRepo{}, &fakeSummarizer{err: errDB}).Profile(t.Context(), "viewer", "learner-1")
		if !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})
}
