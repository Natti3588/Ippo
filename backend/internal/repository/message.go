package repository

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type MessageRepository struct {
	db *sql.DB
	q  *sqlcgen.Queries
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db, q: sqlcgen.New(db)}
}

// ConversationState は会話の相手と、いま送れるかどうかを返す。
// まだ会話がない相手でも返し、相手がいなければ domain.ErrNotFound を返す。
func (r *MessageRepository) ConversationState(ctx context.Context, viewerID, partnerID string) (domain.ConversationState, error) {
	viewer, partner, err := binaryUUIDPair(viewerID, partnerID)
	if err != nil {
		return domain.ConversationState{}, err
	}

	name, err := r.displayName(ctx, partner)
	if err != nil {
		return domain.ConversationState{}, err
	}
	conversation, err := r.conversationID(ctx, viewer, partner)
	if err != nil {
		return domain.ConversationState{}, err
	}
	restriction, err := sendRestriction(ctx, r.q, viewer, partner, conversation)
	if err != nil {
		return domain.ConversationState{}, err
	}

	return domain.ConversationState{
		Partner:     domain.ConversationPartner{Id: partnerID, DisplayName: name},
		Restriction: restriction,
	}, nil
}

// SendMessage はメッセージを保存し、保存したメッセージを返す。最初の1通なら会話も作る。
// 送れない理由があれば *domain.SendRestrictedError、相手がいなければ domain.ErrNotFound を返す。
func (r *MessageRepository) SendMessage(ctx context.Context, senderID, recipientID, body string) (domain.Message, error) {
	sender, recipient, err := binaryUUIDPair(senderID, recipientID)
	if err != nil {
		return domain.Message{}, err
	}
	newID, err := uuid.NewV7()
	if err != nil {
		return domain.Message{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Message{}, fmt.Errorf("トランザクションの開始に失敗: %w", err)
	}
	// コミットしたあとに呼ばれても何も起きない。
	defer tx.Rollback()
	q := r.q.WithTx(tx)

	low, high := orderedPair(sender, recipient)
	err = q.CreateConversation(ctx, sqlcgen.CreateConversationParams{ID: newID[:], UserLowID: low, UserHighID: high})
	if err != nil {
		if e, ok := errors.AsType[*mysql.MySQLError](err); ok && e.Number == mysqlErrNoReferencedRow {
			return domain.Message{}, domain.ErrNotFound
		}
		return domain.Message{}, err
	}

	// 会話の行をロックし、同じ2人の送信を1つずつ進める。
	// これより前に普通の SELECT を流すと、待っているあいだに届いたメッセージが見えなくなる。
	conversation, err := q.LockConversation(ctx, sqlcgen.LockConversationParams{UserLowID: low, UserHighID: high})
	if err != nil {
		return domain.Message{}, err
	}
	for _, user := range [][]byte{low, high} {
		err := q.CreateConversationMember(ctx, sqlcgen.CreateConversationMemberParams{UserID: user, ConversationID: conversation})
		if err != nil {
			return domain.Message{}, err
		}
	}

	restriction, err := sendRestriction(ctx, q, sender, recipient, conversation)
	if err != nil {
		return domain.Message{}, err
	}
	if restriction != domain.SendAllowed {
		return domain.Message{}, &domain.SendRestrictedError{Restriction: restriction}
	}

	// ID はロックのあとに作り、会話の中で ID の順と保存した順をそろえる。
	messageID, err := uuid.NewV7()
	if err != nil {
		return domain.Message{}, err
	}
	err = q.CreateMessage(ctx, sqlcgen.CreateMessageParams{
		ID: messageID[:], ConversationID: conversation, SenderID: sender, Body: body,
	})
	if err != nil {
		return domain.Message{}, err
	}
	row, err := q.GetMessage(ctx, messageID[:])
	if err != nil {
		return domain.Message{}, err
	}
	message, err := toDomainMessage(row)
	if err != nil {
		return domain.Message{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Message{}, err
	}
	return message, nil
}

// ListConversations は自分の会話を、最後のメッセージが新しい順に limit 件まで返す。
func (r *MessageRepository) ListConversations(ctx context.Context, userID string, limit int32) ([]domain.ConversationSummary, error) {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return nil, fmt.Errorf("利用者IDが不正: %w", err)
	}
	rows, err := r.q.ListConversations(ctx, sqlcgen.ListConversationsParams{UserID: uid, Limit: limit})
	if err != nil {
		return nil, err
	}
	out := make([]domain.ConversationSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := toDomainConversationSummary(row)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}
	return out, nil
}

func (r *MessageRepository) CountUnreadConversations(ctx context.Context, userID string) (int64, error) {
	uid, err := toBinaryUUID(userID)
	if err != nil {
		return 0, fmt.Errorf("利用者IDが不正: %w", err)
	}
	return r.q.CountUnreadConversations(ctx, uid)
}

// ListMessages は after を渡すと古い順に、それ以外は新しい順にメッセージを返す。
// before と after はどちらか1つだけを渡す。空文字なら指定がないものとする。
func (r *MessageRepository) ListMessages(ctx context.Context, viewerID, partnerID, before, after string, limit int32) ([]domain.Message, error) {
	viewer, partner, err := binaryUUIDPair(viewerID, partnerID)
	if err != nil {
		return nil, err
	}
	conversation, err := r.conversationID(ctx, viewer, partner)
	if err != nil {
		return nil, err
	}
	if conversation == nil {
		// 会話がないのか、相手がいないのかを分ける。
		if _, err := r.displayName(ctx, partner); err != nil {
			return nil, err
		}
		return []domain.Message{}, nil
	}

	rows, err := r.listMessageRows(ctx, conversation, before, after, limit)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Message, 0, len(rows))
	for _, row := range rows {
		message, err := toDomainMessage(row)
		if err != nil {
			return nil, err
		}
		out = append(out, message)
	}
	return out, nil
}

func (r *MessageRepository) listMessageRows(ctx context.Context, conversation []byte, before, after string, limit int32) ([]sqlcgen.Message, error) {
	switch {
	case before != "":
		id, err := toBinaryUUID(before)
		if err != nil {
			return nil, fmt.Errorf("メッセージIDが不正: %w", err)
		}
		return r.q.ListMessagesBefore(ctx, sqlcgen.ListMessagesBeforeParams{ConversationID: conversation, ID: id, Limit: limit})
	case after != "":
		id, err := toBinaryUUID(after)
		if err != nil {
			return nil, fmt.Errorf("メッセージIDが不正: %w", err)
		}
		return r.q.ListMessagesAfter(ctx, sqlcgen.ListMessagesAfterParams{ConversationID: conversation, ID: id, Limit: limit})
	default:
		return r.q.ListLatestMessages(ctx, sqlcgen.ListLatestMessagesParams{ConversationID: conversation, Limit: limit})
	}
}

// MarkRead は読んだところを、渡されたメッセージまで進める。前には戻さない。
// メッセージがその相手との会話のものでなければ domain.ErrNotFound を返す。
func (r *MessageRepository) MarkRead(ctx context.Context, viewerID, partnerID, messageID string) error {
	viewer, partner, err := binaryUUIDPair(viewerID, partnerID)
	if err != nil {
		return err
	}
	mid, err := toBinaryUUID(messageID)
	if err != nil {
		return fmt.Errorf("メッセージIDが不正: %w", err)
	}

	conversation, err := r.conversationID(ctx, viewer, partner)
	if err != nil {
		return err
	}
	message, err := r.q.GetMessage(ctx, mid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}
	if !bytes.Equal(message.ConversationID, conversation) {
		return domain.ErrNotFound
	}
	return r.q.AdvanceReadPosition(ctx, sqlcgen.AdvanceReadPositionParams{
		MessageID: mid, UserID: viewer, ConversationID: conversation,
	})
}

// conversationID は2人の会話の ID を返す。まだ会話がなければ nil を返す。
func (r *MessageRepository) conversationID(ctx context.Context, a, b []byte) ([]byte, error) {
	low, high := orderedPair(a, b)
	id, err := r.q.GetConversationID(ctx, sqlcgen.GetConversationIDParams{UserLowID: low, UserHighID: high})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return id, err
}

func (r *MessageRepository) displayName(ctx context.Context, userID []byte) (string, error) {
	name, err := r.q.GetDisplayName(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return name, err
}

// sendRestriction は送れない理由を返す。まだ会話がなければ conversation に nil を渡す。
func sendRestriction(ctx context.Context, q *sqlcgen.Queries, me, partner, conversation []byte) (domain.SendRestriction, error) {
	row, err := q.GetSendConditions(ctx, sqlcgen.GetSendConditionsParams{
		Me: me, Partner: partner, ConversationID: conversation,
	})
	if err != nil {
		return "", err
	}
	return domain.SendConditions(row).Restriction(), nil
}

func binaryUUIDPair(userID, partnerID string) (user, partner []byte, err error) {
	user, err = toBinaryUUID(userID)
	if err != nil {
		return nil, nil, fmt.Errorf("利用者IDが不正: %w", err)
	}
	partner, err = toBinaryUUID(partnerID)
	if err != nil {
		return nil, nil, fmt.Errorf("相手のIDが不正: %w", err)
	}
	return user, partner, nil
}

// orderedPair は2つの ID を小さい順に返す。比べ方は MySQL の BINARY と同じ。
func orderedPair(a, b []byte) (low, high []byte) {
	if bytes.Compare(a, b) < 0 {
		return a, b
	}
	return b, a
}
