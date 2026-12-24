package repository

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/google/uuid"
)

func toDomainTopic(t sqlcgen.Topic) (domain.Topic, error) {
	id, err := uuid.FromBytes(t.ID)
	if err != nil {
		return domain.Topic{}, fmt.Errorf("トピックIDの変換に失敗: %w", err)
	}
	return domain.Topic{Id: id.String(), Slug: t.Slug, Name: t.Name}, nil
}

func toDomainTopics(topics []sqlcgen.Topic) ([]domain.Topic, error) {
	out := make([]domain.Topic, 0, len(topics))
	for _, t := range topics {
		d, err := toDomainTopic(t)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func toDomainLearningGoal(g sqlcgen.LearningGoal) (domain.LearningGoal, error) {
	id, err := uuid.FromBytes(g.ID)
	if err != nil {
		return domain.LearningGoal{}, fmt.Errorf("学習目標IDの変換に失敗: %w", err)
	}
	return domain.LearningGoal{Id: id.String(), Slug: g.Slug, Name: g.Name}, nil
}

func toDomainLearningGoals(goals []sqlcgen.LearningGoal) ([]domain.LearningGoal, error) {
	out := make([]domain.LearningGoal, 0, len(goals))
	for _, g := range goals {
		d, err := toDomainLearningGoal(g)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func toDomainLearnerSummary(r sqlcgen.ListLearnersByGoalRow, goals []domain.LearningGoal) (domain.LearnerSummary, error) {
	id, err := uuid.FromBytes(r.ID)
	if err != nil {
		return domain.LearnerSummary{}, fmt.Errorf("学習者IDの変換に失敗: %w", err)
	}
	return domain.LearnerSummary{
		Id:          id.String(),
		DisplayName: r.DisplayName,
		Goals:       goals,
		BioPreview:  r.BioPreview,
		Truncated:   int(r.BioLength) > utf8.RuneCountInString(r.BioPreview),
	}, nil
}

func toDomainConversationSummary(r sqlcgen.ListConversationsRow) (domain.ConversationSummary, error) {
	id, err := uuid.FromBytes(r.LearnerID)
	if err != nil {
		return domain.ConversationSummary{}, fmt.Errorf("学習者IDの変換に失敗: %w", err)
	}
	return domain.ConversationSummary{
		Partner:            domain.ConversationPartner{Id: id.String(), DisplayName: r.DisplayName},
		LastMessagePreview: r.BodyPreview,
		Truncated:          int(r.BodyLength) > utf8.RuneCountInString(r.BodyPreview),
		LastSentAt:         r.LastSentAt,
		HasUnread:          r.HasUnread,
	}, nil
}

func toDomainMessage(m sqlcgen.Message) (domain.Message, error) {
	id, err := uuid.FromBytes(m.ID)
	if err != nil {
		return domain.Message{}, fmt.Errorf("メッセージIDの変換に失敗: %w", err)
	}
	sender, err := uuid.FromBytes(m.SenderID)
	if err != nil {
		return domain.Message{}, fmt.Errorf("送信者IDの変換に失敗: %w", err)
	}
	return domain.Message{Id: id.String(), SenderID: sender.String(), Body: m.Body, SentAt: m.CreatedAt}, nil
}

// toBinaryUUID はドメインの文字列 ID を BINARY(16) 用のバイト列にする。
func toBinaryUUID(s string) ([]byte, error) {
	parsed, err := uuid.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("UUIDの解析に失敗: %w", err)
	}
	b, err := parsed.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("UUIDのバイト列化に失敗: %w", err)
	}
	return b, nil
}

// summaryRow は一覧クエリ3種の行から、変換に必要な値だけを取り出した中間表現。
type summaryRow struct {
	ID           []byte
	AuthorID     []byte
	Title        string
	TopicSlug    string
	TopicName    string
	BodyPreview  string
	BodyLength   int64
	HasImage     bool
	AuthorName   string
	LikeCount    int64
	CommentCount int64
	LikedByMe    bool
	CreatedAt    time.Time
}

// toDomainPostSummary は一覧の1行を要約に変換する。
func toDomainPostSummary(r summaryRow) (domain.PostSummary, error) {
	parsed, err := uuid.FromBytes(r.ID)
	if err != nil {
		return domain.PostSummary{}, fmt.Errorf("投稿IDの変換に失敗: %w", err)
	}
	author, err := uuid.FromBytes(r.AuthorID)
	if err != nil {
		return domain.PostSummary{}, fmt.Errorf("投稿者IDの変換に失敗: %w", err)
	}
	return domain.PostSummary{
		Id:           parsed.String(),
		AuthorID:     author.String(),
		Topic:        domain.Topic{Slug: r.TopicSlug, Name: r.TopicName},
		Title:        r.Title,
		BodyPreview:  r.BodyPreview,
		Truncated:    r.BodyLength > int64(utf8.RuneCountInString(r.BodyPreview)),
		HasImage:     r.HasImage,
		AuthorName:   r.AuthorName,
		LikeCount:    int32(r.LikeCount),
		CommentCount: int32(r.CommentCount),
		LikedByMe:    r.LikedByMe,
		CreatedAt:    r.CreatedAt,
	}, nil
}

func postsFromAllPopular(rows []sqlcgen.ListPostsByPopularRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			TopicSlug:    r.TopicSlug,
			TopicName:    r.TopicName,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func postsFromAllNewest(rows []sqlcgen.ListPostsByNewestRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			TopicSlug:    r.TopicSlug,
			TopicName:    r.TopicName,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func postsFromAllOldest(rows []sqlcgen.ListPostsByOldestRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			TopicSlug:    r.TopicSlug,
			TopicName:    r.TopicName,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func postsFromPopular(rows []sqlcgen.ListPostsByTopicPopularRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func postsFromNewest(rows []sqlcgen.ListPostsByTopicNewestRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func postsFromOldest(rows []sqlcgen.ListPostsByTopicOldestRow) ([]domain.PostSummary, error) {
	out := make([]domain.PostSummary, 0, len(rows))
	for _, r := range rows {
		d, err := toDomainPostSummary(summaryRow{
			ID:           r.ID,
			AuthorID:     r.AuthorID,
			Title:        r.Title,
			BodyPreview:  r.BodyPreview,
			BodyLength:   int64(r.BodyLength),
			HasImage:     r.HasImage,
			AuthorName:   r.AuthorName,
			LikeCount:    r.LikeCount,
			CommentCount: r.CommentCount,
			LikedByMe:    r.LikedByMe,
			CreatedAt:    r.CreatedAt,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// toDomainComment は DB から取得した行をドメインモデルのコメントに変換する。
// 未編集を示す NULL の更新日時は、そのまま nil として扱う。
func toDomainComment(row sqlcgen.GetCommentRow) (domain.Comment, error) {
	id, err := uuid.FromBytes(row.ID)
	if err != nil {
		return domain.Comment{}, err
	}
	postID, err := uuid.FromBytes(row.PostID)
	if err != nil {
		return domain.Comment{}, err
	}
	authorID, err := uuid.FromBytes(row.AuthorID)
	if err != nil {
		return domain.Comment{}, err
	}
	comment := domain.Comment{
		Id: id.String(), PostID: postID.String(), AuthorID: authorID.String(),
		AuthorName: row.AuthorName, Body: row.Body, CreatedAt: row.CreatedAt,
	}
	if row.UpdatedAt.Valid {
		comment.UpdatedAt = &row.UpdatedAt.Time
	}
	return comment, nil
}

// viewerBinaryUUID は閲覧者の ID を BINARY(16) 用のバイト列にする。
//
// 未ログイン（空文字）のときは nil を返す。
func viewerBinaryUUID(viewerID string) ([]byte, error) {
	if viewerID == "" {
		return nil, nil
	}
	id, err := toBinaryUUID(viewerID)
	if err != nil {
		return nil, fmt.Errorf("閲覧者IDが不正: %w", err)
	}
	return id, nil
}

func toDomainUser(u sqlcgen.User) (domain.User, error) {
	id, err := uuid.FromBytes(u.ID)
	if err != nil {
		return domain.User{}, fmt.Errorf("利用者IDの変換に失敗: %w", err)
	}
	return domain.User{
		Id:           id.String(),
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
	}, nil
}

// toDomainUserFromSession はセッション取得の結果を User に変換する。
func toDomainUserFromSession(row sqlcgen.GetSessionWithUserRow) (domain.User, error) {
	id, err := uuid.FromBytes(row.UserID)
	if err != nil {
		return domain.User{}, fmt.Errorf("利用者IDの変換に失敗: %w", err)
	}
	return domain.User{
		Id:          id.String(),
		Email:       row.Email,
		DisplayName: row.DisplayName,
	}, nil
}
