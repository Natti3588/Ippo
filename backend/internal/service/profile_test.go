package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type fakeLearnerRepo struct {
	LearnerRepository
	listErr    error
	replaceErr error

	replaced   bool
	gotUserID  string
	gotGoalIDs []string
	gotBio     string
}

func (f *fakeLearnerRepo) ListLearningGoals(context.Context) ([]domain.LearningGoal, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return []domain.LearningGoal{
		{Id: "id-study-abroad", Slug: "study-abroad", Name: "海外留学"},
		{Id: "id-toeic", Slug: "toeic", Name: "TOEIC"},
		{Id: "id-eiken", Slug: "eiken", Name: "英検"},
		{Id: "id-toefl-ielts", Slug: "toefl-ielts", Name: "TOEFL・IELTS"},
		{Id: "id-conversation", Slug: "conversation", Name: "英会話"},
		{Id: "id-business", Slug: "business", Name: "仕事"},
		{Id: "id-travel", Slug: "travel", Name: "海外旅行"},
	}, nil
}

func (f *fakeLearnerRepo) GetMyProfile(context.Context, string) (domain.MyProfile, error) {
	return domain.MyProfile{}, nil
}

func (f *fakeLearnerRepo) ReplaceMyProfile(_ context.Context, userID string, goalIDs []string, bio string) error {
	f.replaced = true
	f.gotUserID, f.gotGoalIDs, f.gotBio = userID, goalIDs, bio
	return f.replaceErr
}

func TestUpdateMyProfile(t *testing.T) {
	const (
		bioDetail  = "自己紹介は500文字以内にしてください"
		goalDetail = "学習目標の指定が不正です"
	)
	longest := strings.Repeat("あ", 498) + "\n😀"
	errDB := errors.New("db down")

	tests := []struct {
		name       string
		goals      []string
		bio        string
		listErr    error
		replaceErr error

		wantIDs    []string
		wantSlugs  []string
		wantBio    string
		wantDetail string
		wantErr    error
	}{
		{name: "何も選ばず書かない"},
		{
			name:      "送った順にかかわらず一覧の順",
			goals:     []string{"toeic", "study-abroad"},
			wantIDs:   []string{"id-study-abroad", "id-toeic"},
			wantSlugs: []string{"study-abroad", "toeic"},
		},
		{name: "前後の空白を除く", bio: "  よろしく\n", wantBio: "よろしく"},
		{name: "空白だけなら空にする", bio: " \n　"},
		{name: "改行と絵文字を含めて500文字", bio: longest, wantBio: longest},
		{name: "501文字", bio: strings.Repeat("あ", 501), wantDetail: bioDetail},
		{name: "知らない目標", goals: []string{"unknown"}, wantDetail: goalDetail},
		{name: "同じ目標が2つ", goals: []string{"toeic", "toeic"}, wantDetail: goalDetail},
		{name: "一覧を読めない", goals: []string{"toeic"}, listErr: errDB, wantErr: errDB},
		{name: "保存できない", goals: []string{"toeic"}, replaceErr: errDB, wantErr: errDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeLearnerRepo{listErr: tt.listErr, replaceErr: tt.replaceErr}
			got, err := NewLearnerService(repo, nil).UpdateMyProfile(t.Context(), "user-1", tt.goals, tt.bio)

			if tt.wantDetail != "" {
				invalid, ok := errors.AsType[*domain.InvalidInputError](err)
				if !ok || invalid.Detail != tt.wantDetail {
					t.Fatalf("err = %v, want InvalidInputError %q", err, tt.wantDetail)
				}
				if repo.replaced {
					t.Fatal("不正な入力なのに保存した")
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

			if repo.gotUserID != "user-1" || !slices.Equal(repo.gotGoalIDs, tt.wantIDs) || repo.gotBio != tt.wantBio {
				t.Errorf("保存した値 = %q %v %q, want user-1 %v %q", repo.gotUserID, repo.gotGoalIDs, repo.gotBio, tt.wantIDs, tt.wantBio)
			}
			var slugs []string
			for _, goal := range got.Goals {
				slugs = append(slugs, goal.Slug)
			}
			if !slices.Equal(slugs, tt.wantSlugs) || got.Bio != tt.wantBio {
				t.Errorf("返した値 = %v %q, want %v %q", slugs, got.Bio, tt.wantSlugs, tt.wantBio)
			}
		})
	}
}
