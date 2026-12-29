-- name: CreateBlock :exec
INSERT INTO blocks (blocker_id, blocked_id)
VALUES (?, ?)
ON DUPLICATE KEY UPDATE blocker_id = blocker_id;

-- name: DeleteBlock :exec
DELETE FROM blocks
WHERE blocker_id = ? AND blocked_id = ?;

-- name: IsBlocking :one
SELECT EXISTS (
  SELECT 1 FROM blocks
  WHERE blocker_id = ? AND blocked_id = ?
) AS blocking;

-- name: ListBlockedUsers :many
SELECT u.id, u.display_name
FROM blocks b
JOIN users u ON u.id = b.blocked_id
WHERE b.blocker_id = ?
ORDER BY b.created_at DESC, u.id ASC
LIMIT ?;
