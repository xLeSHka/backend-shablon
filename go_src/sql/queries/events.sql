-- name: CreateEventType :one
INSERT INTO event_types (key, name, description, requires_exposure,
                         required_properties, validation_rules, is_archived,
                         created_at, updated_at)
VALUES (sqlc.arg('key'), sqlc.arg('name'), sqlc.narg('description'),
        sqlc.narg('requires_exposure'), sqlc.narg('required_properties'), sqlc.narg('validation_rule'),
        sqlc.narg('is_archived'), sqlc.arg('created_at'), sqlc.arg('updated_at')) RETURNING *;
-- name: GetEventTypeByKey :one
SELECT *
FROM event_types
WHERE key = sqlc.arg('key');
-- name: GetAllEventType :many
SELECT *
FROM event_types
WHERE is_archived = sqlc.narg('is_archived') OR sqlc.narg('is_archived') IS NULL;
-- name: UpdateEventType :one
UPDATE event_types
SET name                = sqlc.arg('name'),
    description         = sqlc.narg('description'),
    requires_exposure   = sqlc.arg('requires_exposure'),
    required_properties = sqlc.arg('required_properties'),
    validation_rules    = sqlc.arg('validation_rules'),
    updated_at          = sqlc.arg('updated_at')
WHERE key = sqlc.arg('key') AND is_archived = false RETURNING *;
-- name: ArchiveEventType :one
UPDATE event_types
SET is_archived = true,
    updated_at = sqlc.arg('updated_at')
WHERE key = sqlc.arg('key') RETURNING *;
-- name: UpdateVariant :exec
UPDATE experiment_variants
SET weight = sqlc.arg('weight')
WHERE experiment_id = sqlc.arg('experiment_id')
  AND is_control = sqlc.arg('is_control');