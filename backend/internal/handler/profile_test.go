package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

const (
	goalsPath     = "/api/goals"
	myProfilePath = "/api/me/profile"
)

type profileStore struct {
	service.LearnerRepository
	savedBy string
	goalIDs []string
	bio     string
}

func (s *profileStore) ListLearningGoals(context.Context) ([]domain.LearningGoal, error) {
	return []domain.LearningGoal{
		{Id: "id-study-abroad", Slug: "study-abroad", Name: "海外留学"},
		{Id: "id-toeic", Slug: "toeic", Name: "TOEIC"},
	}, nil
}

func (s *profileStore) GetMyProfile(context.Context, string) (domain.MyProfile, error) {
	return domain.MyProfile{}, nil
}

func (s *profileStore) ReplaceMyProfile(_ context.Context, userID string, goalIDs []string, bio string) error {
	s.savedBy, s.goalIDs, s.bio = userID, goalIDs, bio
	return nil
}

type fixedStudy struct{}

func (fixedStudy) Summary(context.Context, string) (domain.StudySummary, error) {
	return domain.StudySummary{CurrentStreak: 3, LongestStreak: 5, TotalDays: 10}, nil
}

func profileRouter(repo service.LearnerRepository) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	learner := NewLearnerHandler(service.NewLearnerService(repo, fixedStudy{}), logger)
	return LimitBody(api.HandlerWithOptions(NewServer(nil, nil, nil, nil, learner, nil), api.StdHTTPServerOptions{
		BaseURL: "/api", ErrorHandlerFunc: ParamErrorHandler(logger),
	}))
}

func TestMyProfileRoutes(t *testing.T) {
	studyAbroad := api.LearningGoal{Slug: "study-abroad", Name: "海外留学"}
	toeic := api.LearningGoal{Slug: "toeic", Name: "TOEIC"}

	t.Run("目標はログインなしで読める", func(t *testing.T) {
		raw := commentRequest(t, profileRouter(&profileStore{}), "GET", goalsPath, "", "", 200)
		var goals []api.LearningGoal
		if err := json.Unmarshal(raw, &goals); err != nil || !slices.Equal(goals, []api.LearningGoal{studyAbroad, toeic}) {
			t.Fatalf("goals: %s", raw)
		}
	})

	t.Run("ログインしていなければ読めない", func(t *testing.T) {
		commentRequest(t, profileRouter(&profileStore{}), "GET", myProfilePath, "", "", 401)
	})

	t.Run("選んでいなければ空の配列", func(t *testing.T) {
		raw := commentRequest(t, profileRouter(&profileStore{}), "GET", myProfilePath, "learner", "", 200)
		if got := strings.TrimSpace(string(raw)); got != `{"bio":"","goals":[]}` {
			t.Fatalf("empty: %s", got)
		}
	})

	tests := []struct {
		name, userID, body string
		want               int
	}{
		{"ログインしていなければ保存できない", "", `{"goals":["toeic"],"bio":""}`, 401},
		{"本文がJSONでない", "learner", "{", 400},
		{"知らない目標", "learner", `{"goals":["unknown"],"bio":""}`, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &profileStore{}
			commentRequest(t, profileRouter(repo), "PUT", myProfilePath, tt.userID, tt.body, tt.want)
			if repo.savedBy != "" {
				t.Fatalf("保存した: %+v", repo)
			}
		})
	}

	t.Run("保存した値を返す", func(t *testing.T) {
		repo := &profileStore{}
		raw := commentRequest(t, profileRouter(repo), "PUT", myProfilePath, "learner", `{"goals":["toeic","study-abroad"],"bio":" よろしく "}`, 200)
		var got api.MyProfile
		if err := json.Unmarshal(raw, &got); err != nil || !slices.Equal(got.Goals, []api.LearningGoal{studyAbroad, toeic}) || got.Bio != "よろしく" {
			t.Fatalf("update: %s", raw)
		}
		if repo.savedBy != "learner" || !slices.Equal(repo.goalIDs, []string{"id-study-abroad", "id-toeic"}) || repo.bio != "よろしく" {
			t.Fatalf("saved: %+v", repo)
		}
	})
}
