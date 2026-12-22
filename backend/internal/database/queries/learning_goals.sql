-- name: ListLearningGoals :many
SELECT id, slug, name, display_order
FROM learning_goals
ORDER BY display_order ASC;

-- name: ListLearningGoalsByUser :many
SELECT g.id, g.slug, g.name, g.display_order
FROM learning_goals g
JOIN user_learning_goals ug ON ug.goal_id = g.id
WHERE ug.user_id = ?
ORDER BY g.display_order ASC;

-- name: ListLearningGoalsByUsers :many
SELECT ug.user_id, g.id, g.slug, g.name
FROM learning_goals g
JOIN user_learning_goals ug ON ug.goal_id = g.id
WHERE ug.user_id IN (sqlc.slice('user_ids'))
ORDER BY g.display_order ASC;

-- name: DeleteUserLearningGoal :exec
DELETE FROM user_learning_goals
WHERE user_id = ? AND goal_id = ?;

-- name: CreateUserLearningGoal :exec
INSERT INTO user_learning_goals (user_id, goal_id)
VALUES (?, ?);
