package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/database"
	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/google/uuid"
)

func TestWeeklyRankingMySQL(t *testing.T) {
	raw := os.Getenv("IPPO_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set IPPO_TEST_DATABASE_URL to run against a migrated MySQL database")
	}
	dsn, err := database.AppDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := t.Context()
	repo := NewStudyRepository(db)

	// ほかの学習記録と混ざらないように、アプリができる前の週を使う。
	weekStart := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	weekEnd := weekStart.AddDate(0, 0, 6)

	// createLearner は weekStart の offsets 日後に学習記録がある学習者を作る。
	createLearner := func(name string, offsets ...int) string {
		t.Helper()
		id := uuid.New()
		if err := repo.q.CreateUser(ctx, sqlcgen.CreateUserParams{
			ID: id[:], DisplayName: name, Email: id.String() + "@example.invalid", PasswordHash: "unused",
		}); err != nil {
			t.Fatal(err)
		}
		// t.Context() は後片付けの前に取り消されるので使わない。
		t.Cleanup(func() {
			if _, err := db.ExecContext(context.Background(), "DELETE FROM users WHERE id = ?", id[:]); err != nil {
				t.Errorf("delete user: %v", err)
			}
		})
		for _, offset := range offsets {
			if err := repo.CreateStudyRecord(ctx, id.String(), weekStart.AddDate(0, 0, offset)); err != nil {
				t.Fatal(err)
			}
		}
		return id.String()
	}

	first := createLearner("A", 0, 1, 2)
	second := createLearner("B", 0, 6)
	createLearner("C", 1, 2)
	last := createLearner("D", -1, 3, 7)
	absent := createLearner("E", -1, 7)

	t.Run("上限で切る", func(t *testing.T) {
		entries, err := repo.ListWeeklyRanking(ctx, weekStart, weekEnd, 1)
		if err != nil || len(entries) != 1 || entries[0].UserID != first {
			t.Fatalf("ranking: %+v err=%v", entries, err)
		}
	})

	t.Run("1人の行と順位", func(t *testing.T) {
		wants := []domain.RankingEntry{
			{UserID: first, DisplayName: "A", WeeklyDays: 3, TotalDays: 3, Rank: 1},
			{UserID: second, DisplayName: "B", WeeklyDays: 2, TotalDays: 2, Rank: 2},
			{UserID: last, DisplayName: "D", WeeklyDays: 1, TotalDays: 3, Rank: 4},
		}

		for _, want := range wants {
			if got, err := repo.FindWeeklyRankingEntry(ctx, want.UserID, weekStart, weekEnd); err != nil || got != want {
				t.Errorf("entry: %+v err=%v, want %+v", got, err, want)
			}
		}
	})

	t.Run("その週に学習記録がない", func(t *testing.T) {
		if _, err := repo.FindWeeklyRankingEntry(ctx, absent, weekStart, weekEnd); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})
}
