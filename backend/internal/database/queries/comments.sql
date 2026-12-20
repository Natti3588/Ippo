-- name: CountCommentsByPost :one
SELECT COUNT(*) FROM comments WHERE post_id = ?;

-- name: ListCommentsByPost :many
SELECT c.id, c.post_id, c.author_id, u.display_name AS author_name,
       c.body, c.created_at, c.updated_at
FROM comments c
JOIN users u ON u.id = c.author_id
WHERE c.post_id = ?
ORDER BY c.created_at ASC, c.id ASC
LIMIT ? OFFSET ?;

-- name: CreateComment :exec
INSERT INTO comments (id, post_id, author_id, body)
VALUES (?, ?, ?, ?);

-- name: GetComment :one
SELECT c.id, c.post_id, c.author_id, u.display_name AS author_name,
       c.body, c.created_at, c.updated_at
FROM comments c
JOIN users u ON u.id = c.author_id
WHERE c.id = ?;

-- name: UpdateComment :execrows
UPDATE comments
SET body = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND author_id = ?;

-- name: DeleteComment :execrows
DELETE FROM comments WHERE id = ? AND author_id = ?;
