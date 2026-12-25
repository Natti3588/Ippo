package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

// requireUser はログインしている学習者を返す。ログインしていなければ 401 を書き、false を返す。
func requireUser(w http.ResponseWriter, r *http.Request, logger *slog.Logger) (domain.User, bool) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, logger, http.StatusUnauthorized, "ログインが必要です")
	}
	return user, ok
}

// decodeJSON は本文の JSON を読む。読めなければ 400 を書き、false を返す。
func decodeJSON(w http.ResponseWriter, r *http.Request, logger *slog.Logger, op string, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", op)
		writeProblem(r.Context(), w, logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return false
	}
	return true
}
