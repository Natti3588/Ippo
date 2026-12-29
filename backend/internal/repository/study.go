package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type StudyRepository struct {
	q *sqlcgen.Queries
}

func NewStudyRepository(db *sql.DB) *StudyRepository {
	return &StudyRepository{q: sqlcgen.New(db)}
}

func (r *StudyRepository) CreateStudyRecord(ctx context.Context, userID string, studiedOn time.Time) error {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return fmt.Errorf("利用者IDが不正: %w", err)
	}

	if err := r.q.CreateStudyRecord(ctx, sqlcgen.CreateStudyRecordParams{UserID: uid, StudiedOn: studiedOn}); err != nil {
		if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok && mysqlErr.Number == mysqlErrNoReferencedRow {
			return fmt.Errorf("ユーザーが存在しません: %w", domain.ErrNotFound)
		}

		return err
	}

	return nil
}

func (r *StudyRepository) ListStudyDates(ctx context.Context, userID string) ([]time.Time, error) {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("利用者IDが不正: %w", err)
	}

	studyDates, err := r.q.ListStudyDatesByUser(ctx, uid)
	if err != nil {
		return nil, err
	}

	return studyDates, nil
}

// ListWeeklyRanking は週間学習日数の多い順に limit 人まで返す。順位は入れない。
func (r *StudyRepository) ListWeeklyRanking(ctx context.Context, weekStart, weekEnd time.Time, limit int32) ([]domain.RankingEntry, error) {
	rows, err := r.q.ListWeeklyRanking(ctx, sqlcgen.ListWeeklyRankingParams{WeekStart: weekStart, WeekEnd: weekEnd, Limit: limit})
	if err != nil {
		return nil, err
	}

	out := make([]domain.RankingEntry, 0, len(rows))
	for _, row := range rows {
		uid, err := uuid.FromBytes(row.ID)
		if err != nil {
			return nil, fmt.Errorf("利用者IDの変換に失敗: %w", err)
		}

		out = append(out, domain.RankingEntry{
			UserID:      uid.String(),
			DisplayName: row.DisplayName,
			WeeklyDays:  int32(row.WeeklyDays),
			TotalDays:   int32(row.TotalDays),
		})
	}

	return out, nil
}

// FindWeeklyRankingEntry は1人の行を、全員の中での順位を入れて返す。
// その週に学習記録がなければ domain.ErrNotFound を返す。
func (r *StudyRepository) FindWeeklyRankingEntry(ctx context.Context, userID string, weekStart, weekEnd time.Time) (domain.RankingEntry, error) {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return domain.RankingEntry{}, fmt.Errorf("利用者IDが不正: %w", err)
	}

	row, err := r.q.GetWeeklyRankingEntry(ctx, sqlcgen.GetWeeklyRankingEntryParams{UserID: uid, WeekStart: weekStart, WeekEnd: weekEnd})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.RankingEntry{}, fmt.Errorf("今週の学習記録がありません: %w", domain.ErrNotFound)
		}
		return domain.RankingEntry{}, err
	}

	above, err := r.q.CountLearnersAboveWeeklyDays(ctx, sqlcgen.CountLearnersAboveWeeklyDaysParams{WeekStart: weekStart, WeekEnd: weekEnd, WeeklyDays: row.WeeklyDays})
	if err != nil {
		return domain.RankingEntry{}, err
	}

	return domain.RankingEntry{
		UserID:      userID,
		DisplayName: row.DisplayName,
		WeeklyDays:  int32(row.WeeklyDays),
		TotalDays:   int32(row.TotalDays),
		Rank:        int32(above) + 1,
	}, nil
}
