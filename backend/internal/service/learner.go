package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

const maxBioChars = 500

type LearnerRepository interface {
	ListLearningGoals(ctx context.Context) ([]domain.LearningGoal, error)
	GetMyProfile(ctx context.Context, userID string) (domain.MyProfile, error)
	ReplaceMyProfile(ctx context.Context, userID string, goalIDs []string, bio string) error
}

type LearnerService struct {
	repo LearnerRepository
}

func NewLearnerService(repo LearnerRepository) *LearnerService {
	return &LearnerService{repo: repo}
}

func (s *LearnerService) ListGoals(ctx context.Context) ([]domain.LearningGoal, error) {
	return s.repo.ListLearningGoals(ctx)
}

func (s *LearnerService) MyProfile(ctx context.Context, userID string) (domain.MyProfile, error) {
	return s.repo.GetMyProfile(ctx, userID)
}

// UpdateMyProfile は学習目標と自己紹介を検証して保存し、保存した内容を返す。
// 知らない学習目標、重複した学習目標、長すぎる自己紹介は domain.InvalidInputError を返す。
func (s *LearnerService) UpdateMyProfile(ctx context.Context, userID string, goalSlugs []string, bio string) (domain.MyProfile, error) {
	bio = strings.TrimSpace(bio)
	// DB の CHAR_LENGTH と文字数の数え方をそろえるため、rune 単位で数える。
	if utf8.RuneCountInString(bio) > maxBioChars {
		return domain.MyProfile{}, &domain.InvalidInputError{Detail: "自己紹介は500文字以内にしてください"}
	}

	all, err := s.repo.ListLearningGoals(ctx)
	if err != nil {
		return domain.MyProfile{}, err
	}

	wanted := make(map[string]bool, len(goalSlugs))
	for _, slug := range goalSlugs {
		wanted[slug] = true
	}

	// 送られた順ではなく、一覧の順に並べる。
	goals := make([]domain.LearningGoal, 0, len(goalSlugs))
	ids := make([]string, 0, len(goalSlugs))
	for _, goal := range all {
		if wanted[goal.Slug] {
			goals = append(goals, goal)
			ids = append(ids, goal.Id)
		}
	}
	// 知らない目標か重複した目標があると、見つかった数が送られた数より少なくなる。
	if len(goals) != len(goalSlugs) {
		return domain.MyProfile{}, &domain.InvalidInputError{Detail: "学習目標の指定が不正です"}
	}

	if err := s.repo.ReplaceMyProfile(ctx, userID, ids, bio); err != nil {
		return domain.MyProfile{}, err
	}

	return domain.MyProfile{Goals: goals, Bio: bio}, nil
}
