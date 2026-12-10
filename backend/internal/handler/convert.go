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
// authorId そのものは API に出さない。クライアントが他人の識別子を知る必要がない。
func toAPIPost(p domain.Post, viewerID string) (api.Post, error) {
	id, err := uuid.Parse(p.Id)
	if err != nil {
		return api.Post{}, fmt.Errorf("投稿ID: %qの解析に失敗: %w", p.Id, err)
	}

	var updatedAt *time.Time
	if p.UpdatedAt != nil {
		utc := p.UpdatedAt.UTC()
		updatedAt = &utc
	}
	return api.Post{
		Id:         id,
		Title:      p.Title,
		Body:       p.Body,
		AuthorName: p.AuthorName,
		LikeCount:  p.LikeCount,
		LikedByMe:  p.LikedByMe,
		IsMine:     viewerID != "" && p.AuthorID == viewerID,
		CreatedAt:  p.CreatedAt.UTC(),
		UpdatedAt:  updatedAt,
		Topic:      api.Topic{Slug: p.Topic.Slug, Name: p.Topic.Name},
	}, nil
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

	return api.PostSummary{
		Id:          id,
		Title:       p.Title,
		BodyPreview: p.BodyPreview,
		Truncated:   p.Truncated,
		HasImage:    p.HasImage,
		AuthorName:  p.AuthorName,
		LikeCount:   p.LikeCount,
		LikedByMe:   p.LikedByMe,
		IsMine:      viewerID != "" && p.AuthorID == viewerID,
		CreatedAt:   p.CreatedAt.UTC(),
		Topic:       api.Topic{Name: p.Topic.Name, Slug: p.Topic.Slug},
	}, nil
}

func toAPICurrentUser(u domain.User) api.CurrentUser {
	return api.CurrentUser{
		Email:       openapi_types.Email(u.Email),
		DisplayName: u.DisplayName,
	}
}

func toAPIUploadTicket(t domain.UploadTicket) api.UploadTicket {
	return api.UploadTicket{
		Fields: t.Fields,
		Path:   t.Path,
		Url:    t.URL,
	}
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
