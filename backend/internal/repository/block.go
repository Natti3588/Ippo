package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

// Block は学習者をブロックする。すでにブロックしていても成功する。
// 相手がいなければ domain.ErrNotFound を返す。
func (r *MessageRepository) Block(ctx context.Context, blockerID, blockedID string) error {
	blocker, blocked, err := binaryUUIDPair(blockerID, blockedID)
	if err != nil {
		return err
	}
	err = r.q.CreateBlock(ctx, sqlcgen.CreateBlockParams{BlockerID: blocker, BlockedID: blocked})
	if e, ok := errors.AsType[*mysql.MySQLError](err); ok && e.Number == mysqlErrNoReferencedRow {
		return domain.ErrNotFound
	}
	return err
}

// Unblock はブロックを解除する。ブロックしていなくても成功する。
func (r *MessageRepository) Unblock(ctx context.Context, blockerID, blockedID string) error {
	blocker, blocked, err := binaryUUIDPair(blockerID, blockedID)
	if err != nil {
		return err
	}
	return r.q.DeleteBlock(ctx, sqlcgen.DeleteBlockParams{BlockerID: blocker, BlockedID: blocked})
}

// ListBlocked はブロックした学習者を、ブロックしたのが新しい順に limit 人まで返す。
func (r *MessageRepository) ListBlocked(ctx context.Context, blockerID string, limit int32) ([]domain.BlockedLearner, error) {
	blocker, err := toBinaryUUID(blockerID)
	if err != nil {
		return nil, fmt.Errorf("利用者IDが不正: %w", err)
	}
	rows, err := r.q.ListBlockedUsers(ctx, sqlcgen.ListBlockedUsersParams{BlockerID: blocker, Limit: limit})
	if err != nil {
		return nil, err
	}
	out := make([]domain.BlockedLearner, 0, len(rows))
	for _, row := range rows {
		id, err := uuid.FromBytes(row.ID)
		if err != nil {
			return nil, fmt.Errorf("学習者IDの変換に失敗: %w", err)
		}
		out = append(out, domain.BlockedLearner{Id: id.String(), DisplayName: row.DisplayName})
	}
	return out, nil
}
