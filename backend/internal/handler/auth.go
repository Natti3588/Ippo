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

type AuthHandler struct {
	svc          *service.AuthService
	logger       *slog.Logger
	secureCookie bool
}

func NewAuthHandler(svc *service.AuthService, logger *slog.Logger, secureCookie bool) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger, secureCookie: secureCookie}
}

func (h *AuthHandler) AuthSignup(w http.ResponseWriter, r *http.Request) {
	var req api.AuthSignupJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", "signup")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	user, sess, err := h.svc.SignUp(r.Context(), string(req.Email), req.Password, req.DisplayName)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "signup")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		if errors.Is(err, domain.ErrEmailTaken) {
			writeProblem(r.Context(), w, h.logger, http.StatusConflict, "このメールアドレスは既に使われています")
			return
		}
		h.logger.ErrorContext(r.Context(), "サインアップに失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiUser, err := toAPICurrentUser(user)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "利用者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	setSessionCookie(w, sess.ID, h.secureCookie)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(apiUser); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *AuthHandler) AuthLogin(w http.ResponseWriter, r *http.Request) {
	var req api.AuthLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", "login")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	user, sess, err := h.svc.Login(r.Context(), string(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "メールアドレスまたはパスワードが違います")
			return
		}
		h.logger.ErrorContext(r.Context(), "ログインに失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiUser, err := toAPICurrentUser(user)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "利用者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	setSessionCookie(w, sess.ID, h.secureCookie)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiUser); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *AuthHandler) AuthLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			h.logger.ErrorContext(r.Context(), "ログアウトに失敗", "error", err)
			writeInternalServerError(r.Context(), w, h.logger)
			return
		}
	}

	clearSessionCookie(w, h.secureCookie)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) MeGet(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	apiUser, err := toAPICurrentUser(user)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "利用者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiUser); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *AuthHandler) MeUpdate(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	var req api.MeUpdateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", "meUpdate")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	updated, err := h.svc.UpdateDisplayName(r.Context(), user, req.DisplayName)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "meUpdate")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		h.logger.ErrorContext(r.Context(), "表示名の変更に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiUser, err := toAPICurrentUser(updated)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "利用者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiUser); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}
