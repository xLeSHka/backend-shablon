-- name: CreateMetric :one
INSERT INTO metrics (id, name, type, numerator_event,
                     denominator_event,experiment_id,
                     value_property,percentile,requires_attribution,
                     created_at,updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('name'), sqlc.arg('type'),
        sqlc.narg('numerator_event'), sqlc.narg('denominator_event'), sqlc.arg('experiment_id'),
        sqlc.narg('value_property'), sqlc.narg('percentile'), sqlc.narg('requires_attribution'),
        sqlc.arg('created_at'),sqlc.arg('updated_at')) RETURNING *;
-- name: GetMetricByID :one
SELECT *
FROM metrics
WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id');
-- name: GetMetricByExperiment :many
SELECT *
FROM metrics
WHERE experiment_id = sqlc.arg('experiment_id');
-- name: GetAllMetrics :many
SELECT *
FROM metrics;
-- name: UpdateMetric :one
UPDATE metrics
SET name                = sqlc.arg('name'),
    type         = sqlc.arg('type'),
    numerator_event   = sqlc.narg('numerator_event'),
    denominator_event = sqlc.narg('denominator_event'),
    value_property    = sqlc.narg('value_property'),
    percentile          = sqlc.narg('percentile'),
    requires_attribution = sqlc.narg('requires_attribution'),
    updated_at =sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id') RETURNING *;
-- name: DeleteMetric :exec
DELETE FROM metrics
WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id');