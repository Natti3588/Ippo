-- name: CreateConversation :exec
INSERT INTO conversations (id, user_low_id, user_high_id)
VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE id = id;

-- name: LockConversation :one
SELECT id
FROM conversations
WHERE user_low_id = ? AND user_high_id = ?
FOR UPDATE;

-- name: GetConversationID :one
SELECT id
FROM conversations
WHERE user_low_id = ? AND user_high_id = ?;

-- name: CreateConversationMember :exec
INSERT INTO conversation_members (user_id, conversation_id)
VALUES (?, ?)
ON DUPLICATE KEY UPDATE user_id = user_id;

-- name: AdvanceReadPosition :exec
UPDATE conversation_members
SET last_read_message_id = sqlc.arg(message_id)
WHERE user_id = sqlc.arg(user_id)
  AND conversation_id = sqlc.arg(conversation_id)
  AND last_read_message_id < sqlc.arg(message_id);

-- name: ListConversations :many
SELECT
  u.id AS learner_id,
  u.display_name,
  LEFT(m.body, 100) AS body_preview,
  CHAR_LENGTH(m.body) AS body_length,
  m.created_at AS last_sent_at,
  EXISTS (
    SELECT 1 FROM messages um
    WHERE um.conversation_id = cm.conversation_id
      AND um.id > cm.last_read_message_id
      AND um.sender_id <> cm.user_id
  ) AS has_unread
FROM conversation_members cm
JOIN conversations c ON c.id = cm.conversation_id
JOIN users u ON u.id = IF(c.user_low_id = cm.user_id, c.user_high_id, c.user_low_id)
JOIN messages m ON m.id = (
  SELECT lm.id FROM messages lm
  WHERE lm.conversation_id = cm.conversation_id
  ORDER BY lm.id DESC
  LIMIT 1
)
WHERE cm.user_id = ?
ORDER BY m.id DESC
LIMIT ?;

-- name: CountUnreadConversations :one
SELECT COUNT(*)
FROM conversation_members cm
WHERE cm.user_id = ?
  AND EXISTS (
    SELECT 1 FROM messages m
    WHERE m.conversation_id = cm.conversation_id
      AND m.id > cm.last_read_message_id
      AND m.sender_id <> cm.user_id
  );
