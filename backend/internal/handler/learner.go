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

type LearnerHandler struct {
	svc    *service.LearnerService
	logger *slog.Logger
}

func NewLearnerHandler(svc *service.LearnerService, logger *slog.Logger) *LearnerHandler {
	return &LearnerHandler{svc: svc, logger: logger}
}

func (h *LearnerHandler) GoalsList(w http.ResponseWriter, r *http.Request) {
	goals, err := h.svc.ListGoals(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "学習目標一覧の取得に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(toAPILearningGoals(goals)); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *LearnerHandler) ProfileGet(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	profile, err := h.svc.MyProfile(r.Context(), user.Id)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "学習目標と自己紹介の取得に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(toAPIMyProfile(profile)); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *LearnerHandler) ProfileUpdate(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	var req api.ProfileUpdateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", "profileUpdate")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return
	}

	profile, err := h.svc.UpdateMyProfile(r.Context(), user.Id, req.Goals, req.Bio)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "profileUpdate")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		h.logger.ErrorContext(r.Context(), "学習目標と自己紹介の保存に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(toAPIMyProfile(profile)); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *LearnerHandler) LearnersList(w http.ResponseWriter, r *http.Request, params api.LearnersListParams) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	page := int32(1)
	if params.Page != nil {
		page = *params.Page
	}

	learners, err := h.svc.SearchLearners(r.Context(), user.Id, params.Goal, page)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "searchLearners")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		h.logger.ErrorContext(r.Context(), "ユーザー検索に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiPage, err := toAPILearnerPage(learners)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "学習者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiPage); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *LearnerHandler) LearnersGet(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	profile, err := h.svc.Profile(r.Context(), user.Id, learnerID.String())
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "ユーザーが見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "プロフィールの取得に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiProfile, err := toAPILearnerProfile(profile, user.Id)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "学習者の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiProfile); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}
