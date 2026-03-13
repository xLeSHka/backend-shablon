-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE lower(normalized_email) = lower(sqlc.arg('normalized_email')) LIMIT 1;
-- name: CreateUser :one
INSERT INTO users (id, email, normalized_email, full_name, password_hash, role, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('email'), sqlc.arg('normalized_email'), sqlc.arg('full_name'),
        sqlc.arg('password_hash'), sqlc.arg('role'), sqlc.arg('created_at'), sqlc.arg('updated_at')) RETURNING *;
-- name: UpdateUser :one
UPDATE users
SET email            = sqlc.arg('email'),
    normalized_email = sqlc.arg('normalized_email'),
    full_name        = sqlc.arg('full_name'),
    password_hash    = sqlc.arg('password_hash'),
    role             = sqlc.arg('role'),
    updated_at       = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') RETURNING *;
-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = sqlc.arg('id');
-- name: GetAllUser :many
SELECT *
FROM users
WHERE role = sqlc.narg('role')
   OR sqlc.narg('role') IS NULL
ORDER BY updated_at DESC LIMIT sqlc.arg('limit')
OFFSET sqlc.arg('offset');
-- name: GetTotalUsers :one
SELECT count(*)
FROM users WHERE role = sqlc.narg('role') OR sqlc.narg('role') IS NULL;