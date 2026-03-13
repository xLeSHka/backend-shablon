-- name: CreateGuardrail :one
INSERT INTO guardrails (
    id, experiment_id, metric_id,user_id,enabled,direction, threshold,
    window_seconds, action, created_at, updated_at
) VALUES (sqlc.arg('id'), sqlc.arg('experiment_id'), sqlc.arg('metric_id'),sqlc.arg('user_id'),sqlc.arg('enabled'),sqlc.arg('direction'),
          sqlc.arg('threshold'), sqlc.narg('window_seconds'),
          sqlc.arg('action'), sqlc.arg('created_at'), sqlc.arg('updated_at'))
RETURNING *;
-- name: GetGuardrailByID :one
SELECT g.id, g.experiment_id, g.metric_id,g.user_id,g.direction, g.threshold,g.enabled,
   g.window_seconds, g.action, g.created_at, g.updated_at,
   m.id, m.name, m.type, m.numerator_event, m.denominator_event,
   m.value_property, m.requires_attribution
FROM guardrails g
JOIN metrics m ON g.metric_id = m.id
WHERE g.id = sqlc.arg('id') AND g.experiment_id = sqlc.arg('experiment_id');
-- name: GetGuardrailByExperiment :many
SELECT g.id, g.experiment_id, g.metric_id, g.user_id,g.direction,g.threshold,
   g.window_seconds, g.action, g.created_at, g.updated_at,g.enabled,
   m.id, m.name, m.type, m.numerator_event, m.denominator_event,
   m.value_property, m.requires_attribution
FROM guardrails g
JOIN metrics m ON g.metric_id = m.id
WHERE g.experiment_id = sqlc.arg('experiment_id')
AND (g.enabled = sqlc.narg('enabled') OR sqlc.narg('enabled') IS NULL)
ORDER BY g.created_at;
-- name: UpdateGuardrail :one
UPDATE guardrails
SET metric_id = sqlc.arg('metric_id'),
    enabled = sqlc.arg('enabled'),
    direction = sqlc.arg('direction'),
    threshold = sqlc.arg('threshold'),
    window_seconds = sqlc.arg('window_seconds'),
    action = sqlc.arg('action'),
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id') RETURNING *;
-- name: DeleteGuardrail :exec
DELETE FROM guardrails WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id');
-- name: CreateIncident :one
INSERT INTO guardrail_incidents (
    id, experiment_id, guardrail_id,direction, metric_id,
    triggered_at, metric_value, threshold, action,
    window_seconds, variant_name
) VALUES (sqlc.arg('id'), sqlc.arg('experiment_id'), sqlc.arg('guardrail_id'),
sqlc.arg('direction'),sqlc.arg('metric_id'), sqlc.arg('triggered_at'), sqlc.arg('metric_value'),
sqlc.arg('threshold'), sqlc.arg('action'), sqlc.arg('window_seconds'),
sqlc.arg('variant_name'))
RETURNING *;
-- name: GetIncidents :many
SELECT *
FROM guardrail_incidents
WHERE experiment_id = sqlc.arg('experiment_id')
ORDER BY triggered_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
-- name: GetIncidentsTotal :one
SELECT count(*)
FROM guardrail_incidents
WHERE experiment_id = sqlc.arg('experiment_id');