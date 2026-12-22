-- name: CreateMessage :exec
INSERT INTO messages (id, conversation_id, sender_id, body)
VALUES (?, ?, ?, ?);

-- name: GetMessage :one
SELECT id, conversation_id, sender_id, body, created_at
FROM messages
WHERE id = ?;

-- name: ListLatestMessages :many
SELECT id, conversation_id, sender_id, body, created_at
FROM messages
WHERE conversation_id = ?
ORDER BY id DESC
LIMIT ?;

-- name: ListMessagesBefore :many
SELECT id, conversation_id, sender_id, body, created_at
FROM messages
WHERE conversation_id = ? AND id < ?
ORDER BY id DESC
LIMIT ?;

-- name: ListMessagesAfter :many
SELECT id, conversation_id, sender_id, body, created_at
FROM messages
WHERE conversation_id = ? AND id > ?
ORDER BY id ASC
LIMIT ?;
