package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type LearnerRepository struct {
	db *sql.DB
	q  *sqlcgen.Queries
}

func NewLearnerRepository(db *sql.DB) *LearnerRepository {
	return &LearnerRepository{db: db, q: sqlcgen.New(db)}
}

func (r *LearnerRepository) ListLearningGoals(ctx context.Context) ([]domain.LearningGoal, error) {
	goals, err := r.q.ListLearningGoals(ctx)
	if err != nil {
		return nil, err
	}
	return toDomainLearningGoals(goals)
}

func (r *LearnerRepository) GetMyProfile(ctx context.Context, userID string) (domain.MyProfile, error) {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return domain.MyProfile{}, fmt.Errorf("利用者IDが不正: %w", err)
	}

	bio, err := r.q.GetUserBio(ctx, uid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.MyProfile{}, domain.ErrNotFound
		}
		return domain.MyProfile{}, err
	}

	rows, err := r.q.ListLearningGoalsByUser(ctx, uid)
	if err != nil {
		return domain.MyProfile{}, err
	}

	goals, err := toDomainLearningGoals(rows)
	if err != nil {
		return domain.MyProfile{}, err
	}

	return domain.MyProfile{Goals: goals, Bio: bio}, nil
}

// ReplaceMyProfile は学習目標と自己紹介を、渡された内容にする。
// 今の学習目標と比べ、外した目標だけを消し、新しく選んだ目標だけを足す。
func (r *LearnerRepository) ReplaceMyProfile(ctx context.Context, userID string, goalIDs []string, bio string) error {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return fmt.Errorf("利用者IDが不正: %w", err)
	}

	wanted := make(map[string]bool, len(goalIDs))
	for _, goalID := range goalIDs {
		gid, err := toBinaryUUID(goalID)
		if err != nil {
			return fmt.Errorf("学習目標IDが不正: %w", err)
		}
		wanted[string(gid)] = true
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("トランザクションの開始に失敗: %w", err)
	}
	// コミットしたあとに呼ばれても何も起きない。
	defer tx.Rollback()
	q := r.q.WithTx(tx)

	// 最初に users の行を更新してロックし、同じ学習者の保存を1つずつ進める。
	// ロックの前に今の学習目標を読むと、同時の保存が同じ目標を足して失敗しうる。
	if err := q.UpdateUserBio(ctx, sqlcgen.UpdateUserBioParams{Bio: bio, ID: uid}); err != nil {
		return err
	}

	current, err := q.ListLearningGoalsByUser(ctx, uid)
	if err != nil {
		return err
	}

	for _, goal := range current {
		if wanted[string(goal.ID)] {
			delete(wanted, string(goal.ID))
			continue
		}
		if err := q.DeleteUserLearningGoal(ctx, sqlcgen.DeleteUserLearningGoalParams{UserID: uid, GoalID: goal.ID}); err != nil {
			return err
		}
	}

	// ここで wanted に残っているのは、新しく選んだ目標だけ。
	for goalID := range wanted {
		if err := q.CreateUserLearningGoal(ctx, sqlcgen.CreateUserLearningGoalParams{UserID: uid, GoalID: []byte(goalID)}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *LearnerRepository) CountLearnersByGoal(ctx context.Context, goalID, viewerID string) (int64, error) {
	gid, err := toBinaryUUID(goalID)
	if err != nil {
		return 0, fmt.Errorf("学習目標IDが不正: %w", err)
	}
	vid, err := toBinaryUUID(viewerID)
	if err != nil {
		return 0, fmt.Errorf("利用者IDが不正: %w", err)
	}
	return r.q.CountLearnersByGoal(ctx, sqlcgen.CountLearnersByGoalParams{GoalID: gid, ViewerID: vid})
}

func (r *LearnerRepository) ListLearnersByGoal(ctx context.Context, goalID, viewerID string, limit, offset int32) ([]domain.LearnerSummary, error) {
	gid, err := toBinaryUUID(goalID)
	if err != nil {
		return nil, fmt.Errorf("学習目標IDが不正: %w", err)
	}
	vid, err := toBinaryUUID(viewerID)
	if err != nil {
		return nil, fmt.Errorf("利用者IDが不正: %w", err)
	}

	rows, err := r.q.ListLearnersByGoal(ctx, sqlcgen.ListLearnersByGoalParams{
		GoalID: gid, ViewerID: vid, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []domain.LearnerSummary{}, nil
	}

	ids := make([][]byte, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	// 学習目標は学習者ごとに読まず、1ページ分を1回で読む。
	goalRows, err := r.q.ListLearningGoalsByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	goals := make(map[string][]domain.LearningGoal, len(rows))
	for _, g := range goalRows {
		goal, err := toDomainLearningGoal(sqlcgen.LearningGoal{ID: g.ID, Slug: g.Slug, Name: g.Name})
		if err != nil {
			return nil, err
		}
		goals[string(g.UserID)] = append(goals[string(g.UserID)], goal)
	}

	out := make([]domain.LearnerSummary, 0, len(rows))
	for _, row := range rows {
		learner, err := toDomainLearnerSummary(row, goals[string(row.ID)])
		if err != nil {
			return nil, err
		}
		out = append(out, learner)
	}
	return out, nil
}

// FindLearner は学習者のプロフィールを返す。
// 連続学習日数と累計学習日数は学習日から求める値なので、ここでは入れない。
func (r *LearnerRepository) FindLearner(ctx context.Context, learnerID, viewerID string) (domain.LearnerProfile, error) {
	lid, err := toBinaryUUID(learnerID)
	if err != nil {
		return domain.LearnerProfile{}, fmt.Errorf("学習者IDが不正: %w", err)
	}
	vid, err := toBinaryUUID(viewerID)
	if err != nil {
		return domain.LearnerProfile{}, fmt.Errorf("利用者IDが不正: %w", err)
	}

	row, err := r.q.GetLearner(ctx, lid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.LearnerProfile{}, fmt.Errorf("学習者が存在しません: %w", domain.ErrNotFound)
		}
		return domain.LearnerProfile{}, err
	}

	goalRows, err := r.q.ListLearningGoalsByUser(ctx, lid)
	if err != nil {
		return domain.LearnerProfile{}, err
	}
	goals, err := toDomainLearningGoals(goalRows)
	if err != nil {
		return domain.LearnerProfile{}, err
	}

	blocking, err := r.q.IsBlocking(ctx, sqlcgen.IsBlockingParams{BlockerID: vid, BlockedID: lid})
	if err != nil {
		return domain.LearnerProfile{}, err
	}

	return domain.LearnerProfile{
		Id: learnerID, DisplayName: row.DisplayName, Goals: goals, Bio: row.Bio, Blocking: blocking,
	}, nil
}
