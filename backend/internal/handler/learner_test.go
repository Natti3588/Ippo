package handler

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
)

const (
	viewerID    = "01933530-2e50-77e1-8389-5393b667c1aa"
	learnerID   = "01933532-0e70-7f93-9b5f-0d9801e51d94"
	noGoalID    = "01933534-0e70-7f93-9b5f-0d9801e51d94"
	missingID   = "01933536-0e70-7f93-9b5f-0d9801e51d94"
	searchPath  = "/api/learners?goal=toeic"
	learnerPath = "/api/learners/"
)

type learnerStore struct {
	profileStore
	blocking bool
}

func (s *learnerStore) CountLearnersByGoal(context.Context, string, string) (int64, error) {
	return 1, nil
}

func (s *learnerStore) ListLearnersByGoal(context.Context, string, string, int32, int32) ([]domain.LearnerSummary, error) {
	return []domain.LearnerSummary{{
		Id: learnerID, DisplayName: "ねこ", BioPreview: "毎朝30分", Truncated: true,
		Goals: []domain.LearningGoal{{Id: "id-toeic", Slug: "toeic", Name: "TOEIC"}},
	}}, nil
}

func (s *learnerStore) FindLearner(_ context.Context, id, _ string) (domain.LearnerProfile, error) {
	profile := domain.LearnerProfile{Id: id, DisplayName: "ねこ", Bio: "毎朝30分", Blocking: s.blocking}
	switch id {
	case missingID:
		return domain.LearnerProfile{}, domain.ErrNotFound
	case noGoalID:
		return profile, nil
	}
	profile.Goals = []domain.LearningGoal{{Id: "id-toeic", Slug: "toeic", Name: "TOEIC"}}
	return profile, nil
}

func TestLearnerRoutes(t *testing.T) {
	router := profileRouter(&learnerStore{})
	toeic := []api.LearningGoal{{Slug: "toeic", Name: "TOEIC"}}

	tests := []struct {
		name, path, userID string
		want               int
	}{
		{"ログインしていなければ探せない", searchPath, "", 401},
		{"goalがない", "/api/learners", viewerID, 400},
		{"知らない目標", "/api/learners?goal=unknown", viewerID, 400},
		{"ページ番号が0", searchPath + "&page=0", viewerID, 400},
		{"ログインしていなければプロフィールを読めない", learnerPath + learnerID, "", 401},
		{"IDの形が不正", learnerPath + "abc", viewerID, 400},
		{"いない学習者", learnerPath + missingID, viewerID, 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commentRequest(t, router, "GET", tt.path, tt.userID, "", tt.want)
		})
	}

	t.Run("範囲外のページ", func(t *testing.T) {
		raw := commentRequest(t, router, "GET", searchPath+"&page=3", viewerID, "", 200)
		if got := strings.TrimSpace(string(raw)); got != `{"items":[],"totalPages":1}` {
			t.Fatalf("page: %s", got)
		}
	})

	t.Run("1行の形", func(t *testing.T) {
		raw := commentRequest(t, router, "GET", searchPath, viewerID, "", 200)
		var page api.LearnerPage
		if err := json.Unmarshal(raw, &page); err != nil || len(page.Items) != 1 || page.TotalPages != 1 {
			t.Fatalf("page: %s", raw)
		}
		got := page.Items[0]
		if got.Id.String() != learnerID || got.DisplayName != "ねこ" || got.BioPreview != "毎朝30分" || !got.Truncated || !slices.Equal(got.Goals, toeic) {
			t.Fatalf("item: %s", raw)
		}
	})

	profileTests := []struct {
		name, id string
		wantMe   bool
	}{
		{"自分のプロフィール", viewerID, true},
		{"ほかの学習者のプロフィール", learnerID, false},
	}

	for _, tt := range profileTests {
		t.Run(tt.name, func(t *testing.T) {
			raw := commentRequest(t, router, "GET", learnerPath+tt.id, viewerID, "", 200)
			var got api.LearnerProfile
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if got.Id.String() != tt.id || got.IsMe != tt.wantMe || got.DisplayName != "ねこ" || got.Bio != "毎朝30分" ||
				got.CurrentStreak != 3 || got.TotalDays != 10 || !slices.Equal(got.Goals, toeic) {
				t.Fatalf("profile: %s", raw)
			}
		})
	}

	t.Run("目標のない学習者", func(t *testing.T) {
		raw := commentRequest(t, router, "GET", learnerPath+noGoalID, viewerID, "", 200)
		if !strings.Contains(string(raw), `"goals":[]`) {
			t.Fatalf("profile: %s", raw)
		}
	})
}
