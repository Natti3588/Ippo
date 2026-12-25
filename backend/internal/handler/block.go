package handler

import (
	"net/http"

	"github.com/Natti3588/Ippo/backend/internal/api"
)

func (h *MessageHandler) BlocksList(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUser(w, r, h.logger)
	if !ok {
		return
	}
	blocked, err := h.svc.BlockedLearners(r.Context(), user.Id)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "ブロック一覧の取得に失敗")
		return
	}
	items, err := toAPIBlockedLearners(blocked)
	if err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "ブロック一覧の取得に失敗")
		return
	}
	writeJSON(w, r, h.logger, http.StatusOK, items)
}

func (h *MessageHandler) BlocksAdd(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := requireUser(w, r, h.logger)
	if !ok {
		return
	}
	if err := h.svc.Block(r.Context(), user.Id, learnerID.String()); err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "ブロックに失敗")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *MessageHandler) BlocksRemove(w http.ResponseWriter, r *http.Request, learnerID api.Uuid) {
	user, ok := requireUser(w, r, h.logger)
	if !ok {
		return
	}
	if err := h.svc.Unblock(r.Context(), user.Id, learnerID.String()); err != nil {
		h.writeMessageError(w, r, err, learnerNotFound, "ブロックの解除に失敗")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
