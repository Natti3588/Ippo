package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"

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
	if !decodeJSON(w, r, h.logger, "signup", &req) {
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
	writeJSON(w, r, h.logger, http.StatusCreated, apiUser)
}

func (h *AuthHandler) AuthLogin(w http.ResponseWriter, r *http.Request) {
	var req api.AuthLoginJSONRequestBody
	if !decodeJSON(w, r, h.logger, "login", &req) {
		return
	}

	user, sess, err := h.svc.Login(r.Context(), string(req.Email), req.Password, clientIP(r))
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "メールアドレスまたはパスワードが違います")
			return
		}
		if e, ok := errors.AsType[*domain.TooManyAttemptsError](err); ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(e.RetryAfter.Seconds()))))
			writeProblem(r.Context(), w, h.logger, http.StatusTooManyRequests,
				fmt.Sprintf("ログインの失敗が続いたため、一時的に受け付けていません。約%d分後にもう一度お試しください", int(math.Ceil(e.RetryAfter.Minutes()))))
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
	writeJSON(w, r, h.logger, http.StatusOK, apiUser)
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
	user, ok := requireUser(w, r, h.logger)
	if !ok {
		return
	}

	apiUser, err := toAPICurrentUser(user)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "利用者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	writeJSON(w, r, h.logger, http.StatusOK, apiUser)
}

func (h *AuthHandler) MeUpdate(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUser(w, r, h.logger)
	if !ok {
		return
	}

	var req api.MeUpdateJSONRequestBody
	if !decodeJSON(w, r, h.logger, "meUpdate", &req) {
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

	writeJSON(w, r, h.logger, http.StatusOK, apiUser)
}
