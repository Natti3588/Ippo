package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
)

const commentSizeError = "コメントのデータ容量が上限を超えています"

// PostsListComments は未ログインでも投稿のコメント一覧を取得できる。
func (h *BoardHandler) PostsListComments(w http.ResponseWriter, r *http.Request, postID api.Uuid, params api.PostsListCommentsParams) {
	page := int32(1)
	if params.Page != nil {
		page = *params.Page
	}
	data, err := h.svc.ListComments(r.Context(), postID.String(), page)
	if err != nil {
		h.writeCommentError(w, r, err, "投稿が見つかりません")
		return
	}

	viewer, _ := userFrom(r.Context())
	// nil は JSON で null になるため、0件でも items が [] になるよう make で初期化する。
	items := make([]api.Comment, 0, len(data.Items))
	for _, comment := range data.Items {
		item, err := toAPIComment(comment, viewer.Id)
		if err != nil {
			h.logger.ErrorContext(r.Context(), "コメントの変換に失敗", "error", err)
			writeInternalServerError(r.Context(), w, h.logger)
			return
		}
		items = append(items, item)
	}
	h.writeBoardJSON(w, r, http.StatusOK, api.CommentPage{
		Items: items, TotalCount: data.TotalCount, TotalPages: data.TotalPages,
	})
}

func (h *BoardHandler) PostsCreateComment(w http.ResponseWriter, r *http.Request, postID api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}
	var req api.PostsCreateCommentJSONRequestBody
	if !h.decodeBoardRequest(w, r, "createComment", commentSizeError, &req) {
		return
	}
	// なりすましを防ぐため、作成者IDにはセッションで認証した利用者のIDを使う。
	comment, err := h.svc.CreateComment(r.Context(), postID.String(), user.Id, req.Body)
	if err != nil {
		h.writeCommentError(w, r, err, "投稿が見つかりません")
		return
	}
	h.writeComment(w, r, http.StatusCreated, comment, user.Id)
}

func (h *BoardHandler) CommentsUpdate(w http.ResponseWriter, r *http.Request, commentID api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}
	var req api.CommentsUpdateJSONRequestBody
	if !h.decodeBoardRequest(w, r, "updateComment", commentSizeError, &req) {
		return
	}
	comment, err := h.svc.UpdateComment(r.Context(), commentID.String(), user.Id, req.Body)
	if err != nil {
		h.writeCommentError(w, r, err, "コメントが見つかりません")
		return
	}
	h.writeComment(w, r, http.StatusOK, comment, user.Id)
}

func (h *BoardHandler) CommentsRemove(w http.ResponseWriter, r *http.Request, commentID api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}
	if err := h.svc.DeleteComment(r.Context(), commentID.String(), user.Id); err != nil {
		h.writeCommentError(w, r, err, "コメントが見つかりません")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) writeComment(w http.ResponseWriter, r *http.Request, status int, comment domain.Comment, viewerID string) {
	item, err := toAPIComment(comment, viewerID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "コメントの変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}
	h.writeBoardJSON(w, r, status, item)
}

func (h *BoardHandler) writeBoardJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

// writeCommentError はコメント操作のエラーを HTTP 応答に変換する。
// notFound は投稿とコメントのどちらが見つからなかったかで使い分ける。
func (h *BoardHandler) writeCommentError(w http.ResponseWriter, r *http.Request, err error, notFound string) {
	ctx := r.Context()
	if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
		writeProblem(ctx, w, h.logger, http.StatusBadRequest, e.Detail)
		return
	}
	switch {
	case errors.Is(err, domain.ErrForbidden):
		writeProblem(ctx, w, h.logger, http.StatusForbidden, "自分のコメントのみ編集・削除できます")
	case errors.Is(err, domain.ErrNotFound):
		writeProblem(ctx, w, h.logger, http.StatusNotFound, notFound)
	default:
		h.logger.ErrorContext(ctx, "コメント処理に失敗", "error", err)
		writeInternalServerError(ctx, w, h.logger)
	}
}
