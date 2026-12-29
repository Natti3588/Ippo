-- name: CreateStudyRecord :exec
INSERT INTO study_records (user_id, studied_on)
VALUES (?, ?)
ON DUPLICATE KEY UPDATE user_id = user_id;

-- name: ListStudyDatesByUser :many
SELECT
  studied_on
FROM study_records
WHERE user_id = ?
ORDER BY studied_on DESC;

-- name: ListWeeklyRanking :many
SELECT
  u.id,
  u.display_name,
  COUNT(*) AS weekly_days,
  (
    SELECT COUNT(*) FROM study_records ar
    WHERE ar.user_id = u.id
  ) AS total_days
FROM study_records sr
JOIN users u ON u.id = sr.user_id
WHERE sr.studied_on >= sqlc.arg(week_start)
AND sr.studied_on <= sqlc.arg(week_end)
GROUP BY u.id, u.display_name
ORDER BY weekly_days DESC, MAX(sr.created_at) ASC, u.id ASC
LIMIT ?;

-- name: GetWeeklyRankingEntry :one
SELECT
  u.id,
  u.display_name,
  COUNT(*) AS weekly_days,
  (
    SELECT COUNT(*) FROM study_records ar
    WHERE ar.user_id = u.id
  ) AS total_days
FROM study_records sr
JOIN users u ON u.id = sr.user_id
WHERE sr.user_id = sqlc.arg(user_id)
AND sr.studied_on >= sqlc.arg(week_start)
AND sr.studied_on <= sqlc.arg(week_end)
GROUP BY u.id, u.display_name;

-- name: CountLearnersAboveWeeklyDays :one
SELECT COUNT(*)
FROM (
  SELECT sr.user_id
  FROM study_records sr
  WHERE sr.studied_on >= sqlc.arg(week_start)
  AND sr.studied_on <= sqlc.arg(week_end)
  GROUP BY sr.user_id
  HAVING COUNT(*) > CAST(sqlc.arg(weekly_days) AS SIGNED)
) above;
