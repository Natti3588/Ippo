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
