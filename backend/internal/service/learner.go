package service

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

const maxBioChars = 500

type LearnerRepository interface {
	ListLearningGoals(ctx context.Context) ([]domain.LearningGoal, error)
	GetMyProfile(ctx context.Context, userID string) (domain.MyProfile, error)
	ReplaceMyProfile(ctx context.Context, userID string, goalIDs []string, bio string) error
	CountLearnersByGoal(ctx context.Context, goalID, viewerID string) (int64, error)
	ListLearnersByGoal(ctx context.Context, goalID, viewerID string, limit, offset int32) ([]domain.LearnerSummary, error)
	FindLearner(ctx context.Context, learnerID, viewerID string) (domain.LearnerProfile, error)
}

// StudySummarizer は学習者の学習の記録をまとめて返す。*StudyService が満たす。
type StudySummarizer interface {
	Summary(ctx context.Context, userID string) (domain.StudySummary, error)
}

type LearnerService struct {
	repo  LearnerRepository
	study StudySummarizer
}

func NewLearnerService(repo LearnerRepository, study StudySummarizer) *LearnerService {
	return &LearnerService{repo: repo, study: study}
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

// SearchLearners は学習目標を選んでいる学習者を、見ている学習者を除いてページ単位で返す。
// 最終ページを超えた場合は、総ページ数を保ったまま空の一覧を返す。
func (s *LearnerService) SearchLearners(ctx context.Context, viewerID, goalSlug string, page int32) (domain.LearnerPage, error) {
	if page < 1 {
		return domain.LearnerPage{}, &domain.InvalidInputError{Detail: "ページ番号の指定が不正です"}
	}

	goals, err := s.repo.ListLearningGoals(ctx)
	if err != nil {
		return domain.LearnerPage{}, err
	}
	i := slices.IndexFunc(goals, func(g domain.LearningGoal) bool { return g.Slug == goalSlug })
	if i < 0 {
		return domain.LearnerPage{}, &domain.InvalidInputError{Detail: "学習目標の指定が不正です"}
	}
	goalID := goals[i].Id

	count, err := s.repo.CountLearnersByGoal(ctx, goalID, viewerID)
	if err != nil {
		return domain.LearnerPage{}, err
	}
	result := domain.LearnerPage{TotalPages: totalPages(count)}
	// totalPages は0人でも1を返すため、一覧取得を省くには人数も確認する。
	if count == 0 || page > result.TotalPages {
		return result, nil
	}

	result.Items, err = s.repo.ListLearnersByGoal(ctx, goalID, viewerID, PageSize, (page-1)*PageSize)
	if err != nil {
		return domain.LearnerPage{}, err
	}
	return result, nil
}

// Profile は学習者のプロフィールに、連続学習日数と累計学習日数を入れて返す。
func (s *LearnerService) Profile(ctx context.Context, viewerID, learnerID string) (domain.LearnerProfile, error) {
	profile, err := s.repo.FindLearner(ctx, learnerID, viewerID)
	if err != nil {
		return domain.LearnerProfile{}, err
	}
	summary, err := s.study.Summary(ctx, learnerID)
	if err != nil {
		return domain.LearnerProfile{}, err
	}
	profile.CurrentStreak = summary.CurrentStreak
	profile.TotalDays = summary.TotalDays
	return profile, nil
}
