package handler

import (
	"fmt"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func toAPITopics(topics []domain.Topic) []api.Topic {
	out := make([]api.Topic, 0, len(topics))
	for _, t := range topics {
		out = append(out, api.Topic{
			Slug: t.Slug,
			Name: t.Name,
		})
	}
	return out
}

func toDomainSortOrder(sort *api.SortOrder) (domain.SortOrder, bool) {
	if sort == nil {
		return domain.SortPopular, true
	}

	switch *sort {
	case api.Popular:
		return domain.SortPopular, true
	case api.Newest:
		return domain.SortNewest, true
	case api.Oldest:
		return domain.SortOldest, true
	default:
		return "", false
	}
}

// toAPIPost は投稿を API の形に変換する。
//
// isMine は viewerID との比較で決める。ドメインに持たせないのは、
// 「自分のものか」が投稿の属性ではなく、誰が見ているかによって変わるためである。
func toAPIPost(p domain.Post, viewerID string) (api.Post, error) {
	id, err := uuid.Parse(p.Id)
	if err != nil {
		return api.Post{}, fmt.Errorf("投稿ID: %qの解析に失敗: %w", p.Id, err)
	}
	authorID, err := visibleAuthorID(p.AuthorID, viewerID)
	if err != nil {
		return api.Post{}, err
	}

	var updatedAt *time.Time
	if p.UpdatedAt != nil {
		utc := p.UpdatedAt.UTC()
		updatedAt = &utc
	}
	return api.Post{
		Id:           id,
		Title:        p.Title,
		Body:         p.Body,
		AuthorId:     authorID,
		AuthorName:   p.AuthorName,
		LikeCount:    p.LikeCount,
		CommentCount: p.CommentCount,
		LikedByMe:    p.LikedByMe,
		IsMine:       viewerID != "" && p.AuthorID == viewerID,
		CreatedAt:    p.CreatedAt.UTC(),
		UpdatedAt:    updatedAt,
		Topic:        api.Topic{Slug: p.Topic.Slug, Name: p.Topic.Name},
	}, nil
}

// visibleAuthorID は閲覧者に見せてよい投稿者の ID を返す。未ログインなら nil。
//
// プロフィールはログインした人だけが見られる。ID は UUIDv7 で登録時刻も読み取れるため、
// 未ログインの人には渡さない。
func visibleAuthorID(authorID, viewerID string) (*uuid.UUID, error) {
	if viewerID == "" {
		return nil, nil
	}
	id, err := uuid.Parse(authorID)
	if err != nil {
		return nil, fmt.Errorf("投稿者ID: %qの解析に失敗: %w", authorID, err)
	}
	return &id, nil
}

func toAPIPostSummaries(posts []domain.PostSummary, viewerID string) ([]api.PostSummary, error) {
	out := make([]api.PostSummary, 0, len(posts))
	for _, p := range posts {
		a, err := toAPIPostSummary(p, viewerID)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func toAPIPostSummary(p domain.PostSummary, viewerID string) (api.PostSummary, error) {
	id, err := uuid.Parse(p.Id)
	if err != nil {
		return api.PostSummary{}, fmt.Errorf("投稿ID: %qの解析に失敗: %w", p.Id, err)
	}
	authorID, err := visibleAuthorID(p.AuthorID, viewerID)
	if err != nil {
		return api.PostSummary{}, err
	}

	return api.PostSummary{
		Id:           id,
		Title:        p.Title,
		BodyPreview:  p.BodyPreview,
		Truncated:    p.Truncated,
		HasImage:     p.HasImage,
		AuthorId:     authorID,
		AuthorName:   p.AuthorName,
		LikeCount:    p.LikeCount,
		CommentCount: p.CommentCount,
		LikedByMe:    p.LikedByMe,
		IsMine:       viewerID != "" && p.AuthorID == viewerID,
		CreatedAt:    p.CreatedAt.UTC(),
		Topic:        api.Topic{Name: p.Topic.Name, Slug: p.Topic.Slug},
	}, nil
}

// toAPIComment は作成者 ID を公開せず API の形式に変換する。
// 閲覧者本人が書いた場合だけ IsMine を true、未ログインは false とする。
func toAPIComment(c domain.Comment, viewerID string) (api.Comment, error) {
	id, err := uuid.Parse(c.Id)
	if err != nil {
		return api.Comment{}, err
	}
	postID, err := uuid.Parse(c.PostID)
	if err != nil {
		return api.Comment{}, err
	}
	var updatedAt *time.Time
	if c.UpdatedAt != nil {
		utc := c.UpdatedAt.UTC()
		updatedAt = &utc
	}
	return api.Comment{
		Id:         id,
		PostId:     postID,
		AuthorName: c.AuthorName,
		Body:       c.Body,
		IsMine:     viewerID != "" && viewerID == c.AuthorID,
		CreatedAt:  c.CreatedAt.UTC(),
		UpdatedAt:  updatedAt,
	}, nil
}

func toAPICurrentUser(u domain.User) (api.CurrentUser, error) {
	id, err := uuid.Parse(u.Id)
	if err != nil {
		return api.CurrentUser{}, fmt.Errorf("利用者ID: %qの解析に失敗: %w", u.Id, err)
	}
	return api.CurrentUser{
		Id:          id,
		Email:       openapi_types.Email(u.Email),
		DisplayName: u.DisplayName,
	}, nil
}

func toAPILearningGoals(goals []domain.LearningGoal) []api.LearningGoal {
	out := make([]api.LearningGoal, 0, len(goals))
	for _, g := range goals {
		out = append(out, api.LearningGoal{
			Slug: g.Slug,
			Name: g.Name,
		})
	}
	return out
}

func toAPIMyProfile(p domain.MyProfile) api.MyProfile {
	return api.MyProfile{
		Goals: toAPILearningGoals(p.Goals),
		Bio:   p.Bio,
	}
}

func toAPILearnerPage(p domain.LearnerPage) (api.LearnerPage, error) {
	items := make([]api.LearnerSummary, 0, len(p.Items))
	for _, l := range p.Items {
		id, err := uuid.Parse(l.Id)
		if err != nil {
			return api.LearnerPage{}, fmt.Errorf("学習者ID: %qの解析に失敗: %w", l.Id, err)
		}
		items = append(items, api.LearnerSummary{
			Id:          id,
			DisplayName: l.DisplayName,
			Goals:       toAPILearningGoals(l.Goals),
			BioPreview:  l.BioPreview,
			Truncated:   l.Truncated,
		})
	}
	return api.LearnerPage{Items: items, TotalPages: p.TotalPages}, nil
}

func toAPILearnerProfile(p domain.LearnerProfile, viewerID string) (api.LearnerProfile, error) {
	id, err := uuid.Parse(p.Id)
	if err != nil {
		return api.LearnerProfile{}, fmt.Errorf("学習者ID: %qの解析に失敗: %w", p.Id, err)
	}
	return api.LearnerProfile{
		Id:            id,
		DisplayName:   p.DisplayName,
		Goals:         toAPILearningGoals(p.Goals),
		Bio:           p.Bio,
		CurrentStreak: p.CurrentStreak,
		TotalDays:     p.TotalDays,
		IsMe:          viewerID != "" && p.Id == viewerID,
		Blocking:      p.Blocking,
	}, nil
}

func toAPIConversationPartner(p domain.ConversationPartner) (api.ConversationPartner, error) {
	id, err := uuid.Parse(p.Id)
	if err != nil {
		return api.ConversationPartner{}, fmt.Errorf("学習者ID: %qの解析に失敗: %w", p.Id, err)
	}
	return api.ConversationPartner{Id: id, DisplayName: p.DisplayName}, nil
}

func toAPIConversationSummaries(items []domain.ConversationSummary) ([]api.ConversationSummary, error) {
	out := make([]api.ConversationSummary, 0, len(items))
	for _, c := range items {
		partner, err := toAPIConversationPartner(c.Partner)
		if err != nil {
			return nil, err
		}
		out = append(out, api.ConversationSummary{
			Partner:            partner,
			LastMessagePreview: c.LastMessagePreview,
			Truncated:          c.Truncated,
			LastSentAt:         c.LastSentAt,
			HasUnread:          c.HasUnread,
		})
	}
	return out, nil
}

func toAPIConversationState(s domain.ConversationState) (api.ConversationState, error) {
	partner, err := toAPIConversationPartner(s.Partner)
	if err != nil {
		return api.ConversationState{}, err
	}
	state := api.ConversationState{Partner: partner, CanSend: s.Restriction == domain.SendAllowed}
	if !state.CanSend {
		restriction := api.SendRestriction(s.Restriction)
		state.Restriction = &restriction
	}
	return state, nil
}

func toAPIMessage(m domain.Message, viewerID string) (api.Message, error) {
	id, err := uuid.Parse(m.Id)
	if err != nil {
		return api.Message{}, fmt.Errorf("メッセージID: %qの解析に失敗: %w", m.Id, err)
	}
	return api.Message{Id: id, Body: m.Body, SentAt: m.SentAt, IsMine: m.SenderID == viewerID}, nil
}

func toAPIMessagePage(p domain.MessagePage, viewerID string) (api.MessagePage, error) {
	items := make([]api.Message, 0, len(p.Items))
	for _, m := range p.Items {
		item, err := toAPIMessage(m, viewerID)
		if err != nil {
			return api.MessagePage{}, err
		}
		items = append(items, item)
	}
	return api.MessagePage{Items: items, HasMore: p.HasMore}, nil
}

func toAPIBlockedLearners(items []domain.BlockedLearner) ([]api.BlockedLearner, error) {
	out := make([]api.BlockedLearner, 0, len(items))
	for _, l := range items {
		id, err := uuid.Parse(l.Id)
		if err != nil {
			return nil, fmt.Errorf("学習者ID: %qの解析に失敗: %w", l.Id, err)
		}
		out = append(out, api.BlockedLearner{Id: id, DisplayName: l.DisplayName})
	}
	return out, nil
}

func toAPIStudySummary(s domain.StudySummary) api.StudySummary {
	return api.StudySummary{
		StudiedToday:  s.StudiedToday,
		CurrentStreak: s.CurrentStreak,
		LongestStreak: s.LongestStreak,
		TotalDays:     s.TotalDays,
	}
}

func toAPIRanking(r domain.WeeklyRanking, viewerID string) api.WeeklyRanking {
	entries := make([]api.RankingEntry, 0, len(r.Entries))
	for _, e := range r.Entries {
		entries = append(entries, api.RankingEntry{
			Rank:        e.Rank,
			DisplayName: e.DisplayName,
			WeeklyDays:  e.WeeklyDays,
			TotalDays:   e.TotalDays,
			IsMe:        viewerID != "" && e.UserID == viewerID,
		})
	}
	return api.WeeklyRanking{
		WeekStart: openapi_types.Date{Time: r.WeekStart},
		WeekEnd:   openapi_types.Date{Time: r.WeekEnd},
		Entries:   entries,
	}
}
