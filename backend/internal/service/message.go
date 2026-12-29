package service

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

type MessageRepository interface {
	ConversationState(ctx context.Context, viewerID, partnerID string) (domain.ConversationState, error)
	SendMessage(ctx context.Context, senderID, recipientID, body string) (domain.Message, error)
	ListConversations(ctx context.Context, userID string, limit int32) ([]domain.ConversationSummary, error)
	CountUnreadConversations(ctx context.Context, userID string) (int64, error)
	ListMessages(ctx context.Context, viewerID, partnerID, before, after string, limit int32) ([]domain.Message, error)
	MarkRead(ctx context.Context, viewerID, partnerID, messageID string) error
	Block(ctx context.Context, blockerID, blockedID string) error
	Unblock(ctx context.Context, blockerID, blockedID string) error
	ListBlocked(ctx context.Context, blockerID string, limit int32) ([]domain.BlockedLearner, error)
}

// MessagePageSize は会話の画面で1回に読むメッセージの数。
const MessagePageSize int32 = 50

type MessageService struct {
	repo MessageRepository
}

func NewMessageService(repo MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

// Conversations は最後のメッセージが新しい会話から順に、最大 ListLimit 件を返す。
func (s *MessageService) Conversations(ctx context.Context, userID string) ([]domain.ConversationSummary, error) {
	return s.repo.ListConversations(ctx, userID, ListLimit)
}

// UnreadCount は未読がある会話の数を返す。
func (s *MessageService) UnreadCount(ctx context.Context, userID string) (int32, error) {
	count, err := s.repo.CountUnreadConversations(ctx, userID)
	return int32(count), err
}

func (s *MessageService) ConversationState(ctx context.Context, viewerID, partnerID string) (domain.ConversationState, error) {
	if err := checkPartner(viewerID, partnerID); err != nil {
		return domain.ConversationState{}, err
	}
	return s.repo.ConversationState(ctx, viewerID, partnerID)
}

// Messages はメッセージを古い順に最大50通返す。
// before があればそれより前、after があればそれより後、どちらもなければ最新の分を返す。
func (s *MessageService) Messages(ctx context.Context, viewerID, partnerID, before, after string) (domain.MessagePage, error) {
	if err := checkPartner(viewerID, partnerID); err != nil {
		return domain.MessagePage{}, err
	}
	if before != "" && after != "" {
		return domain.MessagePage{}, &domain.InvalidInputError{Detail: "before と after は同時に指定できません"}
	}

	// 1通多く読み、続きがあるかどうかを決める。
	messages, err := s.repo.ListMessages(ctx, viewerID, partnerID, before, after, MessagePageSize+1)
	if err != nil {
		return domain.MessagePage{}, err
	}
	hasMore := len(messages) > int(MessagePageSize)
	if hasMore {
		messages = messages[:MessagePageSize]
	}
	// after のとき以外は、新しい順に届く。
	if after == "" {
		slices.Reverse(messages)
	}
	return domain.MessagePage{Items: messages, HasMore: hasMore}, nil
}

// Send は本文を検証してメッセージを送る。
// 送れない理由があれば *domain.SendRestrictedError を返す。
func (s *MessageService) Send(ctx context.Context, senderID, recipientID, body string) (domain.Message, error) {
	if err := checkPartner(senderID, recipientID); err != nil {
		return domain.Message{}, err
	}
	body = strings.TrimSpace(body)
	// DB の CHAR_LENGTH と文字数の数え方をそろえるため、rune 単位で数える。
	if n := utf8.RuneCountInString(body); n < 1 || n > 500 {
		return domain.Message{}, &domain.InvalidInputError{Detail: "メッセージは前後の空白を除き1文字以上500文字以内にしてください"}
	}
	return s.repo.SendMessage(ctx, senderID, recipientID, body)
}

func (s *MessageService) MarkRead(ctx context.Context, viewerID, partnerID, messageID string) error {
	if err := checkPartner(viewerID, partnerID); err != nil {
		return err
	}
	return s.repo.MarkRead(ctx, viewerID, partnerID, messageID)
}

// checkPartner は会話の相手に自分を指していないかを確かめる。
func checkPartner(userID, partnerID string) error {
	if userID == partnerID {
		return &domain.InvalidInputError{Detail: "自分とは会話できません"}
	}
	return nil
}
