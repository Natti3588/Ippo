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

-- name: GetSendConditions :one
SELECT
  EXISTS (
    SELECT 1 FROM blocks mb
    WHERE mb.blocker_id = sqlc.arg(me) AND mb.blocked_id = sqlc.arg(partner)
  ) AS blocking,
  EXISTS (
    SELECT 1 FROM blocks pb
    WHERE pb.blocker_id = sqlc.arg(partner) AND pb.blocked_id = sqlc.arg(me)
  ) AS blocked_by_partner,
  EXISTS (
    SELECT 1 FROM messages mm
    WHERE mm.conversation_id = sqlc.arg(conversation_id) AND mm.sender_id = sqlc.arg(me)
  ) AS sent_by_me,
  EXISTS (
    SELECT 1 FROM messages pm
    WHERE pm.conversation_id = sqlc.arg(conversation_id) AND pm.sender_id = sqlc.arg(partner)
  ) AS sent_by_partner;
