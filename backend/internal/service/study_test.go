package service

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

func TestStudyDate(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)

	// 期待値は日付だけなので、読みやすいヘルパーにする
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "日本時間の 0:00 は当日",
			now:  time.Date(2026, 11, 11, 0, 0, 0, 0, jst),
			want: date(2026, 11, 11),
		},
		{
			name: "日本時間の 0:30 は当日",
			now:  time.Date(2026, 11, 11, 0, 30, 0, 0, jst),
			want: date(2026, 11, 11),
		},
		{
			name: "日本時間の 23:59 は当日",
			now:  time.Date(2026, 11, 10, 23, 59, 0, 0, jst),
			want: date(2026, 11, 10),
		},
		{
			name: "年をまたぐ",
			now:  time.Date(2027, 1, 1, 0, 0, 0, 0, jst),
			want: date(2027, 1, 1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := studyDate(tt.now.UTC())
			if !got.Equal(tt.want) {
				t.Errorf("studyDate(%v) = %v, want %v", tt.now, got, tt.want)
			}
		})
	}
}

func TestStreaks(t *testing.T) {
	// 期待値は日付だけなので、読みやすいヘルパーにする
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name          string
		today         time.Time
		studyDays     []time.Time
		currentStreak int32
		longestStreak int32
	}{
		{
			name:          "学習記録がない",
			today:         date(2026, 11, 11),
			studyDays:     nil,
			currentStreak: 0,
			longestStreak: 0,
		},
		{
			name:          "今日だけ",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 11)},
			currentStreak: 1,
			longestStreak: 1,
		},
		{
			name:          "昨日だけなら数は残る",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 10)},
			currentStreak: 1,
			longestStreak: 1,
		},
		{
			name:          "おとといだけなら 0 に戻る",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 9)},
			currentStreak: 0,
			longestStreak: 1,
		},
		{
			name:          "今日まで 3 日続く",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 11), date(2026, 11, 10), date(2026, 11, 9)},
			currentStreak: 3,
			longestStreak: 3,
		},
		{
			name:          "昨日まで 5 日続き、今日はまだ",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 10), date(2026, 11, 9), date(2026, 11, 8), date(2026, 11, 7), date(2026, 11, 6)},
			currentStreak: 5,
			longestStreak: 5,
		},
		{
			name:          "途中で途切れ、前の連続日数のほうが長い",
			today:         date(2026, 11, 11),
			studyDays:     []time.Time{date(2026, 11, 11), date(2026, 11, 10), date(2026, 11, 7), date(2026, 11, 6), date(2026, 11, 5), date(2026, 11, 4)},
			currentStreak: 2,
			longestStreak: 4,
		},
		{
			name:          "月をまたぐ",
			today:         date(2026, 11, 1),
			studyDays:     []time.Time{date(2026, 11, 1), date(2026, 10, 31), date(2026, 10, 30)},
			currentStreak: 3,
			longestStreak: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current, longest := streaks(tt.studyDays, tt.today)
			if current != tt.currentStreak || longest != tt.longestStreak {
				t.Errorf("streaks(%v, %v) = %d, %d, want %d, %d", tt.studyDays, tt.today, current, longest, tt.currentStreak, tt.longestStreak)
			}
		})
	}
}

func TestWeekRange(t *testing.T) {
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name   string
		today  time.Time
		monday time.Time
		sunday time.Time
	}{
		{
			name:   "月曜はその日から",
			today:  date(2026, 11, 30), // 月曜
			monday: date(2026, 11, 30),
			sunday: date(2026, 12, 6),
		},
		{
			name:   "日曜は前の月曜から",
			today:  date(2026, 11, 29), // 日曜
			monday: date(2026, 11, 23),
			sunday: date(2026, 11, 29),
		},
		{
			name:   "週の途中",
			today:  date(2026, 11, 25), // 水曜
			monday: date(2026, 11, 23),
			sunday: date(2026, 11, 29),
		},
		{
			name:   "年をまたぐ",
			today:  date(2026, 12, 31), // 木曜
			monday: date(2026, 12, 28),
			sunday: date(2027, 1, 3),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := weekRange(tt.today)
			if !start.Equal(tt.monday) || !end.Equal(tt.sunday) {
				t.Errorf("weekRange(%v) = %v, %v, want %v, %v", tt.today, start, end, tt.monday, tt.sunday)
			}
		})
	}
}

func TestAssignRanks(t *testing.T) {
	tests := []struct {
		name       string
		weeklyDays []int32
		ranks      []int32
	}{
		{
			name:       "誰もいない",
			weeklyDays: nil,
			ranks:      nil,
		},
		{
			name:       "1 人だけ",
			weeklyDays: []int32{3},
			ranks:      []int32{1},
		},
		{
			name:       "同じ日数がいない",
			weeklyDays: []int32{5, 4, 2},
			ranks:      []int32{1, 2, 3},
		},
		{
			name:       "先頭の 2 人が同じ",
			weeklyDays: []int32{5, 5, 4, 3, 2},
			ranks:      []int32{1, 1, 3, 4, 5},
		},
		{
			name:       "3 人が同じなら次は 4 位",
			weeklyDays: []int32{7, 7, 7, 6},
			ranks:      []int32{1, 1, 1, 4},
		},
		{
			name:       "途中の 2 人が同じ",
			weeklyDays: []int32{3, 2, 2, 1},
			ranks:      []int32{1, 2, 2, 4},
		},
		{
			name:       "全員が同じ",
			weeklyDays: []int32{2, 2, 2},
			ranks:      []int32{1, 1, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// リポジトリが返すのと同じく、週間学習日数の多い順に並んだ行を作る
			entries := make([]domain.RankingEntry, 0, len(tt.weeklyDays))
			for _, d := range tt.weeklyDays {
				entries = append(entries, domain.RankingEntry{WeeklyDays: d})
			}

			assignRanks(entries)

			ranks := make([]int32, 0, len(entries))
			for _, e := range entries {
				ranks = append(ranks, e.Rank)
			}
			if !slices.Equal(ranks, tt.ranks) {
				t.Errorf("週間学習日数 %v の順位 = %v, want %v", tt.weeklyDays, ranks, tt.ranks)
			}
		})
	}
}

type fakeStudyRepository struct {
	StudyRepository
	savedOn    time.Time
	saveErr    error
	dates      []time.Time
	listed     bool
	weekStart  time.Time
	weekEnd    time.Time
	entries    []domain.RankingEntry
	rankingErr error
	limit      int32
	mine       domain.RankingEntry
	mineErr    error
	foundID    string
}

func (r *fakeStudyRepository) CreateStudyRecord(_ context.Context, _ string, studiedOn time.Time) error {
	r.savedOn = studiedOn
	return r.saveErr
}

func (r *fakeStudyRepository) ListStudyDates(_ context.Context, _ string) ([]time.Time, error) {
	r.listed = true
	return r.dates, nil
}

func (r *fakeStudyRepository) ListWeeklyRanking(_ context.Context, weekStart, weekEnd time.Time, limit int32) ([]domain.RankingEntry, error) {
	r.limit = limit
	r.weekStart = weekStart
	r.weekEnd = weekEnd
	return r.entries, r.rankingErr
}

func (r *fakeStudyRepository) FindWeeklyRankingEntry(_ context.Context, userID string, _, _ time.Time) (domain.RankingEntry, error) {
	r.foundID = userID
	return r.mine, r.mineErr
}

func TestSummary(t *testing.T) {
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	// 日本時間では 2026-11-11 の 0:30。本番の time.Now() と同じく UTC で渡す
	now := time.Date(2026, 11, 10, 15, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	tests := []struct {
		name          string
		studyDays     []time.Time
		currentStreak int32
		totalDays     int32
	}{
		{
			name:          "学習記録がない",
			studyDays:     nil,
			currentStreak: 0,
			totalDays:     0,
		},
		{
			name:          "途切れても累計は減らない",
			studyDays:     []time.Time{date(2026, 11, 8), date(2026, 11, 5), date(2026, 11, 1)},
			currentStreak: 0,
			totalDays:     3,
		},
		{
			name:          "今日まで続く",
			studyDays:     []time.Time{date(2026, 11, 11), date(2026, 11, 10)},
			currentStreak: 2,
			totalDays:     2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStudyRepository{dates: tt.studyDays}
			svc := NewStudyService(repo, clock)

			summary, err := svc.Summary(context.Background(), "user-id")
			if err != nil {
				t.Fatalf("Summary が失敗した: %v", err)
			}

			if summary.CurrentStreak != tt.currentStreak {
				t.Errorf("CurrentStreak = %d, want %d", summary.CurrentStreak, tt.currentStreak)
			}
			if summary.TotalDays != tt.totalDays {
				t.Errorf("TotalDays = %d, want %d", summary.TotalDays, tt.totalDays)
			}
		})
	}
}

func TestRecord(t *testing.T) {
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	// 日本時間では 2026-11-11 の 0:30。本番の time.Now() と同じく UTC で渡す
	now := time.Date(2026, 11, 10, 15, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	t.Run("日本時間の日付で保存する", func(t *testing.T) {
		repo := &fakeStudyRepository{}
		svc := NewStudyService(repo, clock)

		if _, err := svc.Record(context.Background(), "user-id"); err != nil {
			t.Fatalf("Record が失敗した: %v", err)
		}

		want := date(2026, 11, 11)
		if !repo.savedOn.Equal(want) {
			t.Errorf("保存した日付 = %v, want %v", repo.savedOn, want)
		}
	})

	t.Run("記録のあとの値を返す", func(t *testing.T) {
		repo := &fakeStudyRepository{
			dates: []time.Time{date(2026, 11, 11), date(2026, 11, 10)},
		}
		svc := NewStudyService(repo, clock)

		summary, err := svc.Record(context.Background(), "user-id")
		if err != nil {
			t.Fatalf("Record が失敗した: %v", err)
		}

		if !summary.StudiedToday {
			t.Error("StudiedToday = false, want true")
		}
		if summary.CurrentStreak != 2 {
			t.Errorf("CurrentStreak = %d, want 2", summary.CurrentStreak)
		}
	})

	t.Run("保存に失敗したらエラーを返す", func(t *testing.T) {
		saveErr := errors.New("保存失敗")
		repo := &fakeStudyRepository{saveErr: saveErr}
		svc := NewStudyService(repo, clock)

		_, err := svc.Record(context.Background(), "user-id")

		// 包んで返してもよいが、元のエラーは辿れるようにする
		if !errors.Is(err, saveErr) {
			t.Fatalf("err = %v, want %v", err, saveErr)
		}
		// 保存できなかったのに、記録済みのような値を作らない
		if repo.listed {
			t.Error("保存に失敗したのに ListStudyDates を呼んでいる")
		}
	})
}

func TestRanking(t *testing.T) {
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	// now は本番の time.Now() と同じく UTC で渡す。日本時間は UTC より 9 時間進んでいる
	weekTests := []struct {
		name   string
		now    time.Time
		monday time.Time
		sunday time.Time
	}{
		{
			name:   "日本時間の月曜 0:30 は新しい週",
			now:    time.Date(2026, 11, 29, 15, 30, 0, 0, time.UTC),
			monday: date(2026, 11, 30),
			sunday: date(2026, 12, 6),
		},
		{
			name:   "日本時間の日曜 23:59 は前の週",
			now:    time.Date(2026, 11, 29, 14, 59, 0, 0, time.UTC),
			monday: date(2026, 11, 23),
			sunday: date(2026, 11, 29),
		},
	}

	for _, tt := range weekTests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStudyRepository{}
			svc := NewStudyService(repo, func() time.Time { return tt.now })

			ranking, err := svc.Ranking(context.Background(), "")
			if err != nil {
				t.Fatalf("Ranking が失敗した: %v", err)
			}

			if !repo.weekStart.Equal(tt.monday) || !repo.weekEnd.Equal(tt.sunday) {
				t.Errorf("リポジトリに渡した週 = %v, %v, want %v, %v", repo.weekStart, repo.weekEnd, tt.monday, tt.sunday)
			}
			if !ranking.WeekStart.Equal(tt.monday) || !ranking.WeekEnd.Equal(tt.sunday) {
				t.Errorf("返した週 = %v, %v, want %v, %v", ranking.WeekStart, ranking.WeekEnd, tt.monday, tt.sunday)
			}
		})
	}

	// 日本時間では 2026-11-30（月）の 0:30
	now := time.Date(2026, 11, 29, 15, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	t.Run("順位を付けて返す", func(t *testing.T) {
		repo := &fakeStudyRepository{
			entries: []domain.RankingEntry{
				{WeeklyDays: 5},
				{WeeklyDays: 5},
				{WeeklyDays: 4},
			},
		}
		svc := NewStudyService(repo, clock)

		ranking, err := svc.Ranking(context.Background(), "")
		if err != nil {
			t.Fatalf("Ranking が失敗した: %v", err)
		}

		ranks := make([]int32, 0, len(ranking.Entries))
		for _, e := range ranking.Entries {
			ranks = append(ranks, e.Rank)
		}
		want := []int32{1, 1, 3}
		if !slices.Equal(ranks, want) {
			t.Errorf("順位 = %v, want %v", ranks, want)
		}
	})

	t.Run("読めなければエラーを返す", func(t *testing.T) {
		rankingErr := errors.New("読み込み失敗")
		repo := &fakeStudyRepository{rankingErr: rankingErr}
		svc := NewStudyService(repo, clock)

		_, err := svc.Ranking(context.Background(), "")

		// 包んで返してもよいが、元のエラーは辿れるようにする
		if !errors.Is(err, rankingErr) {
			t.Fatalf("err = %v, want %v", err, rankingErr)
		}
	})
}

func TestRankingViewer(t *testing.T) {
	findErr := errors.New("読み込み失敗")
	// 全員が 3 日なので、上位に入らない 1 日の学習者は 1 位より下になる
	top := func(n int) []domain.RankingEntry {
		entries := make([]domain.RankingEntry, n)
		for i := range entries {
			entries[i] = domain.RankingEntry{UserID: "user-" + strconv.Itoa(i), WeeklyDays: 3}
		}
		return entries
	}
	mine := domain.RankingEntry{UserID: "me", WeeklyDays: 1, Rank: 131}

	tests := []struct {
		name     string
		viewerID string
		entries  []domain.RankingEntry
		mineErr  error

		wantFound bool
		wantCount int
		wantErr   error
	}{
		{name: "100人に入っていなければ最後に足す", viewerID: "me", entries: top(100), wantFound: true, wantCount: 101},
		{name: "100人に入っていれば足さない", viewerID: "user-99", entries: top(100), wantCount: 100},
		{name: "未ログインなら足さない", viewerID: "", entries: top(100), wantCount: 100},
		{name: "100人に届かなければ探さない", viewerID: "me", entries: top(99), wantCount: 99},
		{name: "今週の学習記録がなければ足さない", viewerID: "me", entries: top(100), mineErr: domain.ErrNotFound, wantFound: true, wantCount: 100},
		{name: "自分の行を読めなければエラーを返す", viewerID: "me", entries: top(100), mineErr: findErr, wantFound: true, wantErr: findErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStudyRepository{entries: tt.entries, mine: mine, mineErr: tt.mineErr}
			svc := NewStudyService(repo, time.Now)

			ranking, err := svc.Ranking(context.Background(), tt.viewerID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if repo.limit != 100 {
				t.Errorf("limit = %d, want 100", repo.limit)
			}
			if found := repo.foundID != ""; found != tt.wantFound {
				t.Errorf("自分の行を探した = %v, want %v", found, tt.wantFound)
			}
			if len(ranking.Entries) != tt.wantCount {
				t.Fatalf("行の数 = %d, want %d", len(ranking.Entries), tt.wantCount)
			}
			if tt.wantCount == 101 && ranking.Entries[100] != mine {
				t.Errorf("最後の行 = %+v, want %+v", ranking.Entries[100], mine)
			}
		})
	}
}
