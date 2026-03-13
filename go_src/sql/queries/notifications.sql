-- name: CreateRule :one
INSERT INTO notification_rules (
    id, user_id ,name, description, enabled, events, channels,
    experiment_ids,severities,metric_ids,environments, recipients, max_notifications,window_seconds, priority,
     created_at, updated_at
) VALUES (sqlc.arg('id'), sqlc.arg('user_id'),sqlc.arg('name'), sqlc.narg('description'),
  sqlc.arg('enabled'), sqlc.arg('events'), sqlc.arg('channels'),
  sqlc.narg('experiment_ids'),sqlc.narg('severities'),sqlc.narg('metric_ids'),sqlc.narg('environments'),
  sqlc.arg('recipients'), sqlc.arg('max_notifications'),sqlc.arg('window_seconds'),
  sqlc.arg('priority'), sqlc.arg('created_at'), sqlc.arg('updated_at')) RETURNING *;
-- name: GetRuleByID :one
SELECT *
FROM notification_rules
WHERE id = sqlc.arg('id') AND user_id = sqlc.arg('user_id');
-- name: GetRules :many
SELECT *
FROM notification_rules
WHERE
    (enabled = sqlc.narg('enabled') OR sqlc.narg('enabled') IS NULL)
    AND (sqlc.narg('event')::text = ANY(events) OR sqlc.narg('event') IS NULL)
    AND ((sqlc.narg('experiment_id')::uuid = ANY(experiment_ids) OR sqlc.narg('experiment_id') IS NULL)
    OR (sqlc.narg('severity')::text = ANY(severities) OR sqlc.narg('severity') IS NULL)
    OR (sqlc.narg('metric_id')::uuid = ANY(metric_ids) OR sqlc.narg('metric_id') IS NULL)
    OR (sqlc.narg('environment')::text = ANY(environments) OR sqlc.narg('environment') IS NULL))
ORDER BY priority ASC, created_at;
-- name: UpdateRule :one
UPDATE notification_rules
SET name = sqlc.arg('name'),
    description = sqlc.narg('description'),
    enabled = sqlc.arg('enabled'),
    events = sqlc.arg('events'),
    channels = sqlc.arg('channels'),
    experiment_ids = sqlc.narg('experiment_ids'),
    severities = sqlc.narg('severities'),
    metric_ids = sqlc.narg('metric_ids'),
    environments = sqlc.narg('environments'),
    recipients = sqlc.arg('recipients'),
    max_notifications = sqlc.arg('max_notifications'),
    window_seconds =  sqlc.arg('window_seconds'),
    priority = sqlc.arg('priority'),
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') AND user_id = sqlc.arg('user_id') RETURNING *;
-- name: DeleteRule :exec
DELETE FROM notification_rules WHERE id = sqlc.arg('id') AND user_id = sqlc.arg('user_id');
