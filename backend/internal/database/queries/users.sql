-- name: CreateUser :exec
INSERT INTO users (id, display_name, email, password_hash)
VALUES (?, ?, ?, ?);

-- name: GetUserByEmail :one
SELECT id, display_name, created_at, email, password_hash, bio
FROM users
WHERE email = ?;

-- name: UpdateUserDisplayName :exec
UPDATE users
SET display_name = ?
WHERE id = ?;

-- name: GetUserBio :one
SELECT bio
FROM users
WHERE id = ?;

-- name: UpdateUserBio :exec
UPDATE users
SET bio = ?
WHERE id = ?;

-- name: GetDisplayName :one
SELECT display_name
FROM users
WHERE id = ?;
