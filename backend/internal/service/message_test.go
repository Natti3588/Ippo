package service

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

// fakeMessageRepo は用意した値を返し、呼ばれた回数と渡された値を残す。
type fakeMessageRepo struct {
	MessageRepository
	messages []domain.Message
	err      error

	calls int
	body  string
	limit int32
}

func (f *fakeMessageRepo) ConversationState(context.Context, string, string) (domain.ConversationState, error) {
	f.calls++
	return domain.ConversationState{}, f.err
}

func (f *fakeMessageRepo) SendMessage(_ context.Context, senderID, _, body string) (domain.Message, error) {
	f.calls++
	f.body = body
	return domain.Message{SenderID: senderID, Body: body}, f.err
}

func (f *fakeMessageRepo) ListMessages(_ context.Context, _, _, _, _ string, limit int32) ([]domain.Message, error) {
	f.calls++
	f.limit = limit
	return f.messages, f.err
}

func (f *fakeMessageRepo) ListConversations(_ context.Context, _ string, limit int32) ([]domain.ConversationSummary, error) {
	f.limit = limit
	return nil, f.err
}

func (f *fakeMessageRepo) ListBlocked(_ context.Context, _ string, limit int32) ([]domain.BlockedLearner, error) {
	f.limit = limit
	return nil, f.err
}

func (f *fakeMessageRepo) MarkRead(context.Context, string, string, string) error {
	f.calls++
	return f.err
}

func (f *fakeMessageRepo) Block(context.Context, string, string) error {
	f.calls++
	return f.err
}

func (f *fakeMessageRepo) Unblock(context.Context, string, string) error {
	f.calls++
	return f.err
}

func checkInvalidInput(t *testing.T, err error, detail string) {
	t.Helper()
	if invalid, ok := errors.AsType[*domain.InvalidInputError](err); !ok || invalid.Detail != detail {
		t.Fatalf("err = %v, want InvalidInputError %q", err, detail)
	}
}

const (
	selfConversationDetail = "自分とは会話できません"
	messageBodyDetail      = "メッセージは前後の空白を除き1文字以上500文字以内にしてください"
)

func TestSend(t *testing.T) {
	tests := []struct {
		name      string
		recipient string
		body      string

		wantDetail string
		wantBody   string
	}{
		{name: "自分に送る", recipient: "me", body: "hi", wantDetail: selfConversationDetail},
		{name: "空白だけ", recipient: "partner", body: " \n　", wantDetail: messageBodyDetail},
		{name: "501文字", recipient: "partner", body: strings.Repeat("あ", 501), wantDetail: messageBodyDetail},
		{name: "500文字", recipient: "partner", body: strings.Repeat("あ", 500), wantBody: strings.Repeat("あ", 500)},
		{name: "前後の空白を除いて渡す", recipient: "partner", body: "  hi  ", wantBody: "hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepo{}
			_, err := NewMessageService(repo).Send(t.Context(), "me", tt.recipient, tt.body)
			if tt.wantDetail != "" {
				checkInvalidInput(t, err, tt.wantDetail)
				if repo.calls != 0 {
					t.Fatal("リポジトリを呼んだ")
				}
				return
			}
			if err != nil || repo.body != tt.wantBody {
				t.Fatalf("渡した本文 = %q, err = %v, want %q", repo.body, err, tt.wantBody)
			}
		})
	}

	t.Run("送れない理由はそのまま返す", func(t *testing.T) {
		repo := &fakeMessageRepo{err: &domain.SendRestrictedError{Restriction: domain.SendAwaitingReply}}
		_, err := NewMessageService(repo).Send(t.Context(), "me", "partner", "hi")
		if restricted, ok := errors.AsType[*domain.SendRestrictedError](err); !ok || restricted.Restriction != domain.SendAwaitingReply {
			t.Fatalf("err = %v, want %q", err, domain.SendAwaitingReply)
		}
	})
}

func TestMessages(t *testing.T) {
	// messages は from から to までの番号を ID に持つメッセージを、その順に並べて返す。
	messages := func(from, to int) []domain.Message {
		step := 1
		if from > to {
			step = -1
		}
		out := []domain.Message{{Id: strconv.Itoa(from)}}
		for n := from; n != to; {
			n += step
			out = append(out, domain.Message{Id: strconv.Itoa(n)})
		}
		return out
	}

	tests := []struct {
		name          string
		partner       string
		before, after string
		messages      []domain.Message
		repoErr       error

		wantDetail string
		wantErr    error
		want       []domain.Message
		wantMore   bool
	}{
		{name: "自分との会話", partner: "me", wantDetail: selfConversationDetail},
		{name: "beforeとafterを両方付ける", partner: "partner", before: "1", after: "2", wantDetail: "before と after は同時に指定できません"},
		{name: "最新の50通", partner: "partner", messages: messages(51, 1), want: messages(2, 51), wantMore: true},
		{name: "50通に足りない", partner: "partner", messages: messages(3, 1), want: messages(1, 3)},
		{name: "beforeも並べ替える", partner: "partner", before: "3", messages: messages(2, 1), want: messages(1, 2)},
		{name: "afterは並べ替えない", partner: "partner", after: "1", messages: messages(2, 3), want: messages(2, 3)},
		{name: "afterで50通を超える", partner: "partner", after: "1", messages: messages(2, 52), want: messages(2, 51), wantMore: true},
		{name: "いない相手", partner: "partner", repoErr: domain.ErrNotFound, wantErr: domain.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepo{messages: tt.messages, err: tt.repoErr}
			got, err := NewMessageService(repo).Messages(t.Context(), "me", tt.partner, tt.before, tt.after)
			if tt.wantDetail != "" {
				checkInvalidInput(t, err, tt.wantDetail)
				if repo.calls != 0 {
					t.Fatal("リポジトリを呼んだ")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if repo.limit != 51 {
				t.Errorf("limit = %d, want 51", repo.limit)
			}
			if !slices.Equal(got.Items, tt.want) || got.HasMore != tt.wantMore {
				t.Errorf("Items = %+v, HasMore = %v, want %+v, %v", got.Items, got.HasMore, tt.want, tt.wantMore)
			}
		})
	}
}

func TestListLimits(t *testing.T) {
	tests := []struct {
		name string
		list func(*MessageService) error
	}{
		{"会話", func(s *MessageService) error { _, err := s.Conversations(t.Context(), "me"); return err }},
		{"ブロック", func(s *MessageService) error { _, err := s.BlockedLearners(t.Context(), "me"); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepo{}
			if err := tt.list(NewMessageService(repo)); err != nil {
				t.Fatal(err)
			}
			if repo.limit != 100 {
				t.Errorf("limit = %d, want 100", repo.limit)
			}
		})
	}
}

func TestSelfTargets(t *testing.T) {
	tests := []struct {
		name       string
		call       func(*MessageService) error
		wantDetail string
	}{
		{
			name: "会話の状態",
			call: func(s *MessageService) error {
				_, err := s.ConversationState(t.Context(), "me", "me")
				return err
			},
			wantDetail: selfConversationDetail,
		},
		{
			name:       "読んだところ",
			call:       func(s *MessageService) error { return s.MarkRead(t.Context(), "me", "me", "message") },
			wantDetail: selfConversationDetail,
		},
		{
			name:       "ブロック",
			call:       func(s *MessageService) error { return s.Block(t.Context(), "me", "me") },
			wantDetail: "自分はブロックできません",
		},
		{
			name: "ブロックの解除",
			call: func(s *MessageService) error { return s.Unblock(t.Context(), "me", "me") },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeMessageRepo{}
			err := tt.call(NewMessageService(repo))
			if tt.wantDetail == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			checkInvalidInput(t, err, tt.wantDetail)
			if repo.calls != 0 {
				t.Fatal("リポジトリを呼んだ")
			}
		})
	}
}
