package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

const (
	messageID         = "01933538-0e70-7f93-9b5f-0d9801e51d94"
	conversationsPath = "/api/me/conversations"
	partnerPath       = conversationsPath + "/" + learnerID
	blocksPath        = "/api/me/blocks"
)

// messageStore は用意した値を返し、渡された ID と本文を残す。
type messageStore struct {
	restriction domain.SendRestriction
	messages    []domain.Message
	sendErr     error

	userID, partnerID, body, readID string
}

func (s *messageStore) ConversationState(_ context.Context, viewerID, partnerID string) (domain.ConversationState, error) {
	return domain.ConversationState{
		Partner:     domain.ConversationPartner{Id: partnerID, DisplayName: "ねこ"},
		Restriction: s.restriction,
	}, nil
}

func (s *messageStore) SendMessage(_ context.Context, senderID, recipientID, body string) (domain.Message, error) {
	s.userID, s.partnerID, s.body = senderID, recipientID, body
	if s.sendErr != nil {
		return domain.Message{}, s.sendErr
	}
	return domain.Message{Id: messageID, SenderID: senderID, Body: body, SentAt: time.Now()}, nil
}

func (s *messageStore) ListConversations(context.Context, string, int32) ([]domain.ConversationSummary, error) {
	return nil, nil
}

func (s *messageStore) CountUnreadConversations(context.Context, string) (int64, error) {
	return 2, nil
}

func (s *messageStore) ListMessages(context.Context, string, string, string, string, int32) ([]domain.Message, error) {
	return s.messages, nil
}

func (s *messageStore) MarkRead(_ context.Context, viewerID, partnerID, messageID string) error {
	s.userID, s.partnerID, s.readID = viewerID, partnerID, messageID
	return nil
}

func (s *messageStore) Block(_ context.Context, blockerID, blockedID string) error {
	s.userID, s.partnerID = blockerID, blockedID
	return nil
}

func (s *messageStore) Unblock(_ context.Context, blockerID, blockedID string) error {
	s.userID, s.partnerID = blockerID, blockedID
	return nil
}

func (s *messageStore) ListBlocked(context.Context, string, int32) ([]domain.BlockedLearner, error) {
	return nil, nil
}

func messageRouter(repo service.MessageRepository) http.Handler {
	logger := slog.New(slog.DiscardHandler)
	message := NewMessageHandler(service.NewMessageService(repo), logger)
	return LimitBody(api.HandlerWithOptions(NewServer(nil, nil, nil, nil, nil, message), api.StdHTTPServerOptions{
		BaseURL: "/api", ErrorHandlerFunc: ParamErrorHandler(logger),
	}))
}

func TestMessageRoutes(t *testing.T) {
	readBody := `{"messageId":"` + messageID + `"}`

	tests := []struct {
		name, method, path, userID, body string
		want                             int
	}{
		{"ログインしていなければ会話の一覧を読めない", "GET", conversationsPath, "", "", 401},
		{"ログインしていなければ未読の数を読めない", "GET", conversationsPath + "/unread-count", "", "", 401},
		{"ログインしていなければ会話の状態を読めない", "GET", partnerPath, "", "", 401},
		{"ログインしていなければメッセージを読めない", "GET", partnerPath + "/messages", "", "", 401},
		{"ログインしていなければ送れない", "POST", partnerPath + "/messages", "", `{"body":"hi"}`, 401},
		{"ログインしていなければ読んだところを進められない", "PUT", partnerPath + "/read", "", readBody, 401},
		{"ログインしていなければブロックの一覧を読めない", "GET", blocksPath, "", "", 401},
		{"ログインしていなければブロックできない", "PUT", blocksPath + "/" + learnerID, "", "", 401},
		{"ログインしていなければブロックを解除できない", "DELETE", blocksPath + "/" + learnerID, "", "", 401},
		{"beforeとafterを両方付ける", "GET", partnerPath + "/messages?before=" + messageID + "&after=" + messageID, viewerID, "", 400},
		{"自分を指す", "GET", conversationsPath + "/" + viewerID, viewerID, "", 400},
		{"IDの形が不正", "GET", conversationsPath + "/abc", viewerID, "", 400},
		{"自分をブロックする", "PUT", blocksPath + "/" + viewerID, viewerID, "", 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &messageStore{}
			commentRequest(t, messageRouter(repo), tt.method, tt.path, tt.userID, tt.body, tt.want)
			if repo.userID != "" {
				t.Fatalf("リポジトリを呼んだ: %+v", repo)
			}
		})
	}

	bodyTests := []struct{ name, path, want string }{
		{"unread-countはlearnerIdに取られない", conversationsPath + "/unread-count", `{"count":2}`},
		{"会話がなければ空の配列", conversationsPath, `[]`},
		{"ブロックがなければ空の配列", blocksPath, `[]`},
		{"会話のない相手のメッセージ", partnerPath + "/messages", `{"hasMore":false,"items":[]}`},
	}

	for _, tt := range bodyTests {
		t.Run(tt.name, func(t *testing.T) {
			raw := commentRequest(t, messageRouter(&messageStore{}), "GET", tt.path, viewerID, "", 200)
			if got := strings.TrimSpace(string(raw)); got != tt.want {
				t.Fatalf("body = %s, want %s", got, tt.want)
			}
		})
	}

	t.Run("送る", func(t *testing.T) {
		repo := &messageStore{}
		raw := commentRequest(t, messageRouter(repo), "POST", partnerPath+"/messages", viewerID, `{"body":"  hi "}`, 201)
		var got api.Message
		if err := json.Unmarshal(raw, &got); err != nil || got.Id.String() != messageID || got.Body != "hi" || !got.IsMine || got.SentAt.IsZero() {
			t.Fatalf("message: %s", raw)
		}
		if repo.userID != viewerID || repo.partnerID != learnerID {
			t.Fatalf("送った人 = %q, 相手 = %q", repo.userID, repo.partnerID)
		}
	})

	restrictionTests := []struct {
		restriction domain.SendRestriction
		detail      string
	}{
		{domain.SendAwaitingReply, "相手から返事が来るまで、次のメッセージは送れません"},
		{domain.SendBlocking, "ブロックしています。解除は相手のプロフィールからできます"},
		{domain.SendUnavailable, "このユーザーにはメッセージを送れません"},
	}

	for _, tt := range restrictionTests {
		t.Run("送れない理由 "+string(tt.restriction), func(t *testing.T) {
			repo := &messageStore{sendErr: &domain.SendRestrictedError{Restriction: tt.restriction}}
			raw := commentRequest(t, messageRouter(repo), "POST", partnerPath+"/messages", viewerID, `{"body":"hi"}`, 403)
			var got api.ProblemDetails
			if err := json.Unmarshal(raw, &got); err != nil || got.Detail != tt.detail {
				t.Fatalf("problem: %s", raw)
			}
		})
	}

	stateTests := []struct {
		name        string
		restriction domain.SendRestriction
		want        string
	}{
		{"送れる状態", domain.SendAllowed, `{"canSend":true,"partner":{"displayName":"ねこ","id":"` + learnerID + `"}}`},
		{"送れない状態", domain.SendUnavailable, `{"canSend":false,"partner":{"displayName":"ねこ","id":"` + learnerID + `"},"restriction":"unavailable"}`},
	}

	for _, tt := range stateTests {
		t.Run(tt.name, func(t *testing.T) {
			raw := commentRequest(t, messageRouter(&messageStore{restriction: tt.restriction}), "GET", partnerPath, viewerID, "", 200)
			if got := strings.TrimSpace(string(raw)); got != tt.want {
				t.Fatalf("state = %s, want %s", got, tt.want)
			}
		})
	}

	t.Run("相手のメッセージ", func(t *testing.T) {
		repo := &messageStore{messages: []domain.Message{{Id: messageID, SenderID: learnerID, Body: "hi", SentAt: time.Now()}}}
		raw := commentRequest(t, messageRouter(repo), "GET", partnerPath+"/messages", viewerID, "", 200)
		var got api.MessagePage
		if err := json.Unmarshal(raw, &got); err != nil || len(got.Items) != 1 || got.Items[0].IsMine {
			t.Fatalf("messages: %s", raw)
		}
	})

	writeTests := []struct {
		name, method, path, body, readID string
	}{
		{"読んだところ", "PUT", partnerPath + "/read", readBody, messageID},
		{"ブロック", "PUT", blocksPath + "/" + learnerID, "", ""},
		{"ブロックの解除", "DELETE", blocksPath + "/" + learnerID, "", ""},
	}

	for _, tt := range writeTests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &messageStore{}
			commentRequest(t, messageRouter(repo), tt.method, tt.path, viewerID, tt.body, 204)
			if repo.userID != viewerID || repo.partnerID != learnerID || repo.readID != tt.readID {
				t.Fatalf("渡した値: %+v", repo)
			}
		})
	}

	t.Run("プロフィールのブロック", func(t *testing.T) {
		raw := commentRequest(t, profileRouter(&learnerStore{blocking: true}), "GET", learnerPath+learnerID, viewerID, "", 200)
		var got api.LearnerProfile
		if err := json.Unmarshal(raw, &got); err != nil || !got.Blocking {
			t.Fatalf("profile: %s", raw)
		}
	})
}
