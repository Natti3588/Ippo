package service

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

var jst = time.FixedZone("JST", 9*60*60)

func studyDate(now time.Time) time.Time {
	t := now.In(jst)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func streaks(dates []time.Time, today time.Time) (current, longest int32) {
	if len(dates) == 0 {
		return 0, 0
	}

	run := int32(1)
	longest = 1

	// 最初の連の長さ。連続学習日数の候補になる
	var firstRun int32
	broken := false

	for i := 1; i < len(dates); i++ {
		// dates は新しい順なので、dates[i] の翌日が dates[i-1] なら続いている
		if dates[i].AddDate(0, 0, 1).Equal(dates[i-1]) {
			run++
		} else {
			if !broken {
				firstRun = run
				broken = true
			}
			run = 1
		}
		longest = max(longest, run)
	}

	// 一度も途切れなければ、全部が最初の連
	if !broken {
		firstRun = run
	}

	// 今日まだ記録がなくても、昨日が学習日なら数は残る
	yesterday := today.AddDate(0, 0, -1)
	if dates[0].Equal(today) || dates[0].Equal(yesterday) {
		current = firstRun
	}
	return current, longest
}

// weekRange は今日を含む週の月曜と日曜を返す
func weekRange(today time.Time) (start, end time.Time) {
	// 引数 today から年・月・日を取り出す
	y, m, d := today.Date()
	base := time.Date(y, m, d, 0, 0, 0, 0, today.Location())

	// 月曜を 0 とした経過日数に変換する
	offset := (int(base.Weekday()) + 6) % 7

	start = base.AddDate(0, 0, -offset) // 月曜 00:00
	end = start.AddDate(0, 0, 6)        // 日曜 00:00
	return
}

// assignRanks は週間学習日数の多い順に並んだ entries に順位を入れる
func assignRanks(entries []domain.RankingEntry) {
	for i := range entries {
		if i > 0 && entries[i].WeeklyDays == entries[i-1].WeeklyDays {
			entries[i].Rank = entries[i-1].Rank
		} else {
			entries[i].Rank = int32(i + 1)
		}
	}
}

type StudyRepository interface {
	CreateStudyRecord(ctx context.Context, userID string, studiedOn time.Time) error
	ListStudyDates(ctx context.Context, userID string) ([]time.Time, error)
	ListWeeklyRanking(ctx context.Context, weekStart, weekEnd time.Time, limit int32) ([]domain.RankingEntry, error)
	FindWeeklyRankingEntry(ctx context.Context, userID string, weekStart, weekEnd time.Time) (domain.RankingEntry, error)
}

type StudyService struct {
	repo StudyRepository
	now  func() time.Time
}

func NewStudyService(repo StudyRepository, now func() time.Time) *StudyService {
	return &StudyService{repo: repo, now: now}
}

// Summary は今日の学習記録の有無と、連続・最長連続・累計の学習日数を返す。
func (s *StudyService) Summary(ctx context.Context, userID string) (domain.StudySummary, error) {
	return s.summaryOn(ctx, userID, studyDate(s.now()))
}

// Record は今日の学習記録を付けてから、Summary と同じ値を返す。
// 今日の日付は1回だけ求め、保存と集計で同じ日を使う。
func (s *StudyService) Record(ctx context.Context, userID string) (domain.StudySummary, error) {
	today := studyDate(s.now())
	if err := s.repo.CreateStudyRecord(ctx, userID, today); err != nil {
		return domain.StudySummary{}, err
	}
	return s.summaryOn(ctx, userID, today)
}

func (s *StudyService) summaryOn(ctx context.Context, userID string, today time.Time) (domain.StudySummary, error) {
	dates, err := s.repo.ListStudyDates(ctx, userID)
	if err != nil {
		return domain.StudySummary{}, err
	}
	current, longest := streaks(dates, today)
	return domain.StudySummary{
		StudiedToday:  len(dates) > 0 && dates[0].Equal(today),
		CurrentStreak: current,
		LongestStreak: longest,
		TotalDays:     int32(len(dates)),
	}, nil
}

// Ranking は今週の学習者を週間学習日数の多い順に並べ、順位を付けて最大 ListLimit 人を返す。
// viewerID の学習者がその中に入っていなければ、最後にその人の行を足す。未ログインなら viewerID は空文字。
func (s *StudyService) Ranking(ctx context.Context, viewerID string) (domain.WeeklyRanking, error) {
	weekStart, weekEnd := weekRange(studyDate(s.now()))
	entries, err := s.repo.ListWeeklyRanking(ctx, weekStart, weekEnd, ListLimit)
	if err != nil {
		return domain.WeeklyRanking{}, err
	}
	assignRanks(entries)

	// 上限より少なければ全員が載っているので、足す行はない。
	if viewerID != "" && len(entries) >= int(ListLimit) &&
		!slices.ContainsFunc(entries, func(e domain.RankingEntry) bool { return e.UserID == viewerID }) {
		mine, err := s.repo.FindWeeklyRankingEntry(ctx, viewerID, weekStart, weekEnd)
		switch {
		case err == nil:
			entries = append(entries, mine)
		case !errors.Is(err, domain.ErrNotFound):
			return domain.WeeklyRanking{}, err
		}
	}

	return domain.WeeklyRanking{
		WeekStart: weekStart,
		WeekEnd:   weekEnd,
		Entries:   entries,
	}, nil
}
