package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

// CountCommentsByPost は投稿に付いたコメントの件数を返す。
// コメントが0件のときと区別するため、投稿自体が存在しない場合は domain.ErrNotFound を返す。
func (r *BoardRepository) CountCommentsByPost(ctx context.Context, postID string) (int64, error) {
	id, err := toBinaryUUID(postID)
	if err != nil {
		return 0, err
	}
	count, err := r.q.CountCommentsByPost(ctx, id)
	if err != nil || count > 0 {
		return count, err
	}
	// COUNT(*) が0のときだけ、投稿そのものが存在するかを確かめる。
	_, err = r.q.GetPostAuthor(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, err
	}
	return 0, nil
}

// ListCommentsByPost は指定した投稿のコメントを古い順に返す。
// 作成日時が同じ場合は ID の昇順で並べ、ページをまたいでも表示順がずれないようにする。
func (r *BoardRepository) ListCommentsByPost(ctx context.Context, postID string, limit, offset int32) ([]domain.Comment, error) {
	id, err := toBinaryUUID(postID)
	if err != nil {
		return nil, err
	}
	rows, err := r.q.ListCommentsByPost(ctx, sqlcgen.ListCommentsByPostParams{
		PostID: id, Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]domain.Comment, 0, len(rows))
	for _, row := range rows {
		// sqlc はクエリごとに別の型を生成するため、1件取得時の型に変換して処理を共通化する。
		comment, err := toDomainComment(sqlcgen.GetCommentRow(row))
		if err != nil {
			return nil, err
		}
		items = append(items, comment)
	}
	return items, nil
}

// GetComment は指定したコメントを1件取得し、存在しない場合は domain.ErrNotFound を返す。
func (r *BoardRepository) GetComment(ctx context.Context, commentID string) (domain.Comment, error) {
	id, err := toBinaryUUID(commentID)
	if err != nil {
		return domain.Comment{}, err
	}
	return r.getComment(ctx, id)
}

func (r *BoardRepository) getComment(ctx context.Context, id []byte) (domain.Comment, error) {
	row, err := r.q.GetComment(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Comment{}, domain.ErrNotFound
		}
		return domain.Comment{}, err
	}
	return toDomainComment(row)
}

// CreateComment はコメントを保存後、書いた人の表示名と
// DB が設定した作成日時を含めて取得する。
func (r *BoardRepository) CreateComment(ctx context.Context, postID, authorID, body string) (domain.Comment, error) {
	post, err := toBinaryUUID(postID)
	if err != nil {
		return domain.Comment{}, err
	}
	author, err := toBinaryUUID(authorID)
	if err != nil {
		return domain.Comment{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return domain.Comment{}, err
	}
	err = r.q.CreateComment(ctx, sqlcgen.CreateCommentParams{
		ID: id[:], PostID: post, AuthorID: author, Body: body,
	})
	if err != nil {
		// 保存時に親投稿かコメント作成者が既に削除されていると、外部キー制約違反になる。
		if e, ok := errors.AsType[*mysql.MySQLError](err); ok && e.Number == mysqlErrNoReferencedRow {
			return domain.Comment{}, domain.ErrNotFound
		}
		return domain.Comment{}, err
	}
	return r.getComment(ctx, id[:])
}

// UpdateComment はコメントIDと作成者IDの両方が一致するコメントの本文を更新する。
// 権限の判定は呼び出し元で事前に済ませている前提とする。
func (r *BoardRepository) UpdateComment(ctx context.Context, commentID, authorID, body string) (domain.Comment, error) {
	id, err := toBinaryUUID(commentID)
	if err != nil {
		return domain.Comment{}, err
	}
	author, err := toBinaryUUID(authorID)
	if err != nil {
		return domain.Comment{}, err
	}
	// 同じ秒に同じ本文で保存すると更新件数は0になる。再取得して削除と区別する。
	_, err = r.q.UpdateComment(ctx, sqlcgen.UpdateCommentParams{ID: id, AuthorID: author, Body: body})
	if err != nil {
		return domain.Comment{}, err
	}
	return r.getComment(ctx, id)
}

// DeleteComment はコメントIDと作成者IDの両方が一致するコメントを削除し、
// 対象がなければ domain.ErrNotFound を返す。
func (r *BoardRepository) DeleteComment(ctx context.Context, commentID, authorID string) error {
	id, err := toBinaryUUID(commentID)
	if err != nil {
		return err
	}
	author, err := toBinaryUUID(authorID)
	if err != nil {
		return err
	}
	n, err := r.q.DeleteComment(ctx, sqlcgen.DeleteCommentParams{ID: id, AuthorID: author})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
