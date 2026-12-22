-- name: CountLearnersByGoal :one
SELECT COUNT(*)
FROM user_learning_goals
WHERE goal_id = sqlc.arg(goal_id) AND user_id <> sqlc.arg(viewer_id);

-- name: ListLearnersByGoal :many
SELECT
  u.id,
  u.display_name,
  LEFT(u.bio, 100)   AS bio_preview,
  CHAR_LENGTH(u.bio) AS bio_length
FROM user_learning_goals ug
JOIN users u ON u.id = ug.user_id
LEFT JOIN study_records sr ON sr.user_id = u.id
  AND sr.studied_on = (
    SELECT MAX(lr.studied_on) FROM study_records lr
    WHERE lr.user_id = u.id
  )
WHERE ug.goal_id = sqlc.arg(goal_id) AND ug.user_id <> sqlc.arg(viewer_id)
ORDER BY sr.studied_on DESC, sr.created_at DESC, u.id ASC
LIMIT ? OFFSET ?;

-- name: GetLearner :one
SELECT id, display_name, bio
FROM users
WHERE id = ?;
