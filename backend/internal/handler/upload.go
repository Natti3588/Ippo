package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/postimage"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

type UploadHandler struct {
	svc    *service.UploadService
	logger *slog.Logger
	busy   sync.Mutex
}

func NewUploadHandler(svc *service.UploadService, logger *slog.Logger) *UploadHandler {
	return &UploadHandler{svc: svc, logger: logger}
}

func (h *UploadHandler) UploadsCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if _, ok := userFrom(ctx); !ok {
		writeProblem(ctx, w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}
	if !h.busy.TryLock() {
		writeProblem(ctx, w, h.logger, http.StatusServiceUnavailable, "画像を処理中です。少し待ってからお試しください")
		return
	}
	defer h.busy.Unlock()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeProblem(ctx, w, h.logger, http.StatusRequestEntityTooLarge, "10 MiB 以下の画像を選んでください")
		} else {
			writeProblem(ctx, w, h.logger, http.StatusBadRequest, "画像を受信できませんでした")
		}
		return
	}

	path, err := h.svc.Upload(ctx, data, r.Header.Get("Content-Type"))
	if err != nil {
		switch {
		case errors.Is(err, postimage.ErrInvalidImage):
			writeProblem(ctx, w, h.logger, http.StatusBadRequest, "この画像は読み込めませんでした")
		case errors.Is(err, postimage.ErrTooLarge):
			writeProblem(ctx, w, h.logger, http.StatusRequestEntityTooLarge, "画像が大きすぎます。縦横をそれぞれ 8,192 px 以下、全体を 1,600 万画素以下にしてください")
		case errors.Is(err, postimage.ErrUnsupportedType):
			writeProblem(ctx, w, h.logger, http.StatusUnsupportedMediaType, "JPEG または PNG の画像を選んでください")
		case errors.Is(err, domain.ErrUploadUnavailable), errors.Is(err, context.DeadlineExceeded):
			h.logger.WarnContext(ctx, "画像の保存先を利用できません", "error", err)
			writeProblem(ctx, w, h.logger, http.StatusServiceUnavailable, "いまは画像を保存できません。時間をおいてお試しください")
		case errors.Is(err, context.Canceled):
			return
		default:
			h.logger.ErrorContext(ctx, "画像の保存に失敗", "error", err)
			writeInternalServerError(ctx, w, h.logger)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(api.UploadedImage{Path: path}); err != nil {
		h.logger.ErrorContext(ctx, "レスポンスの書き込みに失敗", "error", err)
	}
}
