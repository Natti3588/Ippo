package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/Natti3588/Ippo/backend/internal/service"
)

type BoardHandler struct {
	svc    *service.BoardService
	logger *slog.Logger
}

func NewBoardHandler(svc *service.BoardService, logger *slog.Logger) *BoardHandler {
	return &BoardHandler{svc: svc, logger: logger}
}

func (h *BoardHandler) TopicsList(w http.ResponseWriter, r *http.Request) {
	topics, err := h.svc.ListTopics(r.Context())
	if err != nil {
		writeInternalServerError(r.Context(), w, h.logger)
		h.logger.ErrorContext(r.Context(), "トピック一覧の取得に失敗", "error", err)
		return
	}
	apiTopics := toAPITopics(topics)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiTopics); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
		return
	}
}

func (h *BoardHandler) TopicsListPosts(w http.ResponseWriter, r *http.Request, slug string, params api.TopicsListPostsParams) {
	sort, ok := toDomainSortOrder(params.Sort)
	if !ok {
		h.logger.InfoContext(r.Context(), "並び順の指定が不正です", "op", "listPosts")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "並び順の指定が不正です")
		return
	}

	page := int32(1)
	if params.Page != nil {
		page = *params.Page
	}
	if page < 1 {
		h.logger.InfoContext(r.Context(), "ページ番号の指定が不正です", "op", "listPosts")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "ページ番号の指定が不正です")
		return
	}

	// 未ログインでも読める。その場合 likedByMe と isMine は false になる。
	var viewerID string
	if user, ok := userFrom(r.Context()); ok {
		viewerID = user.Id
	}

	pageData, err := h.svc.ListPostsByTopic(r.Context(), slug, sort, viewerID, page)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "トピックが見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "投稿一覧の取得に失敗", "error", err, "slug", slug)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	items, err := toAPIPostSummaries(pageData.Items, viewerID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿要約の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.PostPage{Items: items, TotalPages: pageData.TotalPages}); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *BoardHandler) PostsList(w http.ResponseWriter, r *http.Request, params api.PostsListParams) {
	sort, ok := toDomainSortOrder(params.Sort)
	if !ok {
		h.logger.InfoContext(r.Context(), "並び順の指定が不正です", "op", "postsList")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "並び順の指定が不正です")
		return
	}

	page := int32(1)
	if params.Page != nil {
		page = *params.Page
	}
	if page < 1 {
		h.logger.InfoContext(r.Context(), "ページ番号の指定が不正です", "op", "postsList")
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "ページ番号の指定が不正です")
		return
	}

	// 未ログインでも読める。その場合 likedByMe と isMine は false になる。
	var viewerID string
	if user, ok := userFrom(r.Context()); ok {
		viewerID = user.Id
	}

	pageData, err := h.svc.ListPosts(r.Context(), sort, viewerID, page)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿一覧の取得に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	items, err := toAPIPostSummaries(pageData.Items, viewerID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿要約の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.PostPage{Items: items, TotalPages: pageData.TotalPages}); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *BoardHandler) PostsGet(w http.ResponseWriter, r *http.Request, postId api.Uuid) {
	// 未ログインでも読める。その場合 likedByMe と isMine は false になる。
	var viewerID string
	if user, ok := userFrom(r.Context()); ok {
		viewerID = user.Id
	}

	post, err := h.svc.GetPost(r.Context(), postId.String(), viewerID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "投稿が見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "投稿の取得に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiPost, err := toAPIPost(post, viewerID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiPost); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

const postSizeError = "投稿データの容量が上限を超えています"

// decodeBoardRequest は投稿やコメントのリクエストJSONを読み取る。
// 読み取りに失敗した場合はエラー応答を書き込んだうえで false を返す。
func (h *BoardHandler) decodeBoardRequest(w http.ResponseWriter, r *http.Request, op, sizeError string, dst any) bool {
	// JSON の末尾の空白も含めて、LimitBody が制限したリクエスト全体を読み取る。
	body, err := io.ReadAll(r.Body)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeProblem(r.Context(), w, h.logger, http.StatusRequestEntityTooLarge, sizeError)
		return false
	}
	if err == nil {
		err = json.Unmarshal(body, dst)
	}
	if err != nil {
		h.logger.InfoContext(r.Context(), "リクエストを解釈できません", "error", err, "op", op)
		writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, "リクエストの形式が不正です")
		return false
	}
	return true
}

func (h *BoardHandler) TopicsCreatePost(w http.ResponseWriter, r *http.Request, slug string) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	var req api.TopicsCreatePostJSONRequestBody
	if !h.decodeBoardRequest(w, r, "createPost", postSizeError, &req) {
		return
	}

	post, err := h.svc.CreatePost(r.Context(), slug, user, req.Title, req.Body)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "createPost")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "トピックが見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "投稿の作成に失敗", "error", err, "slug", slug)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiPost, err := toAPIPost(post, user.Id)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(apiPost); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}

func (h *BoardHandler) PostsLike(w http.ResponseWriter, r *http.Request, postId api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	if err := h.svc.Like(r.Context(), postId.String(), user.Id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "投稿が見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "いいねの追加に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) PostsUnlike(w http.ResponseWriter, r *http.Request, postId api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	if err := h.svc.Unlike(r.Context(), postId.String(), user.Id); err != nil {
		h.logger.ErrorContext(r.Context(), "いいねの取り消しに失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) PostsRemove(w http.ResponseWriter, r *http.Request, postId api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	if err := h.svc.DeletePost(r.Context(), postId.String(), user.Id); err != nil {
		if errors.Is(err, domain.ErrForbidden) {
			writeProblem(r.Context(), w, h.logger, http.StatusForbidden, "自分の投稿だけ削除できます")
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "投稿が見つかりません")
			return
		}
		h.logger.ErrorContext(r.Context(), "投稿の削除に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) PostsUpdate(w http.ResponseWriter, r *http.Request, postId api.Uuid) {
	user, ok := userFrom(r.Context())
	if !ok {
		writeProblem(r.Context(), w, h.logger, http.StatusUnauthorized, "ログインが必要です")
		return
	}

	var req api.PostsUpdateJSONRequestBody
	if !h.decodeBoardRequest(w, r, "updatePost", postSizeError, &req) {
		return
	}

	post, err := h.svc.UpdatePost(r.Context(), postId.String(), user, req.Title, req.Body)
	if err != nil {
		if e, ok := errors.AsType[*domain.InvalidInputError](err); ok {
			h.logger.InfoContext(r.Context(), "入力が不正", "error", err, "op", "updatePost")
			writeProblem(r.Context(), w, h.logger, http.StatusBadRequest, e.Detail)
			return
		}
		if errors.Is(err, domain.ErrForbidden) {
			writeProblem(r.Context(), w, h.logger, http.StatusForbidden, "自分の投稿だけ編集できます")
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(r.Context(), w, h.logger, http.StatusNotFound, "投稿が見つかりません")
			return
		}

		h.logger.ErrorContext(r.Context(), "投稿の編集に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	apiPost, err := toAPIPost(post, user.Id)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "投稿の変換に失敗", "error", err)
		writeInternalServerError(r.Context(), w, h.logger)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiPost); err != nil {
		h.logger.ErrorContext(r.Context(), "レスポンスの書き込みに失敗", "error", err)
	}
}
