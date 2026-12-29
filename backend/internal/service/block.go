package service

import (
	"context"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

func (s *MessageService) Block(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return &domain.InvalidInputError{Detail: "自分はブロックできません"}
	}
	return s.repo.Block(ctx, blockerID, blockedID)
}

func (s *MessageService) Unblock(ctx context.Context, blockerID, blockedID string) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

// BlockedLearners はブロックしたのが新しい順に、最大 ListLimit 人を返す。
func (s *MessageService) BlockedLearners(ctx context.Context, blockerID string) ([]domain.BlockedLearner, error) {
	return s.repo.ListBlocked(ctx, blockerID, ListLimit)
}
