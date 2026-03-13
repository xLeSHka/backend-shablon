-- name: CreateFeature :one
INSERT INTO feature_flags (id, key, description, value_type, default_value, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('key'), sqlc.narg('description'), sqlc.arg('value_type'), sqlc.arg('default_value'),
        sqlc.arg('created_at'), sqlc.arg('updated_at')) RETURNING *;
-- name: UpdateFeature :one
UPDATE feature_flags
SET default_value = sqlc.arg('default_value'),
    updated_at    = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') RETURNING *;
-- name: GetFeatureByID :one
SELECT *
FROM feature_flags
WHERE id = sqlc.arg('id');
-- name: GetFeatureByKey :one
SELECT *
FROM feature_flags
WHERE key = sqlc.arg('key');
-- name: GetAllFeature :many
SELECT *
FROM feature_flags
ORDER BY updated_at DESC LIMIT sqlc.arg('limit')
OFFSET sqlc.arg('offset');
-- name: GetTotalFeatures :one
SELECT count(*)
FROM feature_flags;
-- name: GetAllFeatures :many
SELECT *
FROM feature_flags;