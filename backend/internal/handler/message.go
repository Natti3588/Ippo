package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

const learnerNotFound = "ユーザーが見つかりません"

type MessageHandler struct {
	svc    *service.MessageService
	logger *slog.Logger
}

func NewMessageHandler(svc *service.MessageService, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{svc: svc, logger: logger}
}

func (h *MessageHandler) ConversationsList(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	conversations, err := h.svc.Conversations(r.Context(), user.Id)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "会話一覧の取得に失敗")
		return
	}
	items, err := toAPIConversationSummaries(conversations)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "会話一覧の取得に失敗")
		return
	}
	h.writeMessageJSON(w, r, http.StatusOK, items)
}

func (h *MessageHandler) ConversationsUnreadCount(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	count, err := h.svc.UnreadCount(r.Context(), user.Id)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "未読数の取得に失敗")
		return
	}
	h.writeMessageJSON(w, r, http.StatusOK, api.UnreadCount{Count: count})
}

func (h *MessageHandler) ConversationsGet(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	state, err := h.svc.ConversationState(r.Context(), user.Id, learnerID.String())
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "会話状態の取得に失敗")
		return
	}
	body, err := toAPIConversationState(state)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "会話状態の取得に失敗")
		return
	}
	h.writeMessageJSON(w, r, http.StatusOK, body)
}

func (h *MessageHandler) ConversationsListMessages(w http.ResponseWriter, r *http.Request, learnerID api.Uuid, params api.ConversationsListMessagesParams) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	var before, after string
	if params.Before != nil {
		before = params.Before.String()
	}
	if params.After != nil {
		after = params.After.String()
	}
	page, err := h.svc.Messages(r.Context(), user.Id, learnerID.String(), before, after)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "メッセージの取得に失敗")
		return
	}
	body, err := toAPIMessagePage(page, user.Id)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "メッセージの取得に失敗")
		return
	}
	h.writeMessageJSON(w, r, http.StatusOK, body)
}

func (h *MessageHandler) ConversationsSendMessage(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	var req api.ConversationsSendMessageJSONRequestBody
	if !h.decodeMessageRequest(w, r, "sendMessage", &req) {
		return
	}
	message, err := h.svc.Send(r.Context(), user.Id, learnerID.String(), req.Body)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "メッセージの送信に失敗")
		return
	}
	body, err := toAPIMessage(message, user.Id)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "メッセージの送信に失敗")
		return
	}
	h.writeMessageJSON(w, r, http.StatusCreated, body)
}

func (h *MessageHandler) ConversationsMarkRead(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}
	var req api.ConversationsMarkReadJSONRequestBody
	if !h.decodeMessageRequest(w, r, "markRead", &req) {
		return
	}
	if err := h.svc.MarkRead(r.Context(), user.Id, learnerID.String(), req.MessageId.String()); err != nil {
		h.writeMessageError(w, r, err, "メッセージが見つかりません", "既読位置の更新に失敗")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// requireUser はログインしている学習者を返す。ログインしていなければ 401 を書き、false を返す。
func (h *MessageHandler) requireUser(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
	}
	return user, ok
}

// decodeMessageRequest は本文の JSON を読む。読めなければ 400 を書き、false を返す。
func (h *MessageHandler) decodeMessageRequest(w http.ResponseWriter, r *http.Request, op string, req any) bool {
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", op)
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return false
	}
	return true
}

func (h *MessageHandler) writeMessageJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

// writeMessageError は会話とブロックのエラーを HTTP 応答に変換する。
// notFound は 404 のときに返す文、failure は 500 のときにログに残す文。
func (h *MessageHandler) writeMessageError(w http.ResponseWriter, r *http.Request, err error, notFound, failure string) {
	ctx := r.Context()
	if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
		h.logger.InfoContext(ctx, "入力が不正", "error", err)
		writeProblem(ctx, w, h.logger, http.StatusBadRequest, e.Detail)
		return
	}
	if e, ok := errors.AsType[*domain.SendRestrictedError](err); ok {
		h.logger.InfoContext(ctx, "送信不可のためメッセージの送信を拒否", "restriction", e.Restriction)
		writeProblem(ctx, w, h.logger, http.StatusForbidden, restrictionDetail(e.Restriction))
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		writeProblem(ctx, w, h.logger, http.StatusNotFound, notFound)
		return
	}
	h.logger.ErrorContext(ctx, failure, "error", err)
	writeInternalServerError(ctx, w, h.logger)
}

// restrictionDetail は送れない理由を、画面に出す文にする。
// 相手にブロックされていることが分かる文は返さない。
func restrictionDetail(restriction domain.SendRestriction) string {
	switch restriction {
	case domain.SendAwaitingReply:
		return "相手から返事が来るまで、次のメッセージは送れません"
	case domain.SendBlocking:
		return "ブロックしています。解除は相手のプロフィールからできます"
	default:
		return "このユーザーにはメッセージを送れません"
	}
}
