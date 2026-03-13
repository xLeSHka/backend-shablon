-- name: CreateLearning :one
INSERT INTO experiment_learnings (
    experiment_id, hypothesis, metric_id, result, action,
    outcome, insights, layer_id, flag_key, target,reason,
    created_by, created_at, updated_at
) VALUES (
sqlc.arg('experiment_id'),sqlc.arg('hypothesis'),
sqlc.arg('metric_id'),sqlc.arg('result'),sqlc.arg('action'),
sqlc.arg('outcome'),sqlc.narg('insights'),
sqlc.narg('layer_id'),sqlc.arg('flag_key'),sqlc.narg('target'),sqlc.arg('reason'),
sqlc.arg('created_by'),sqlc.arg('created_at'),sqlc.arg('updated_at')
) RETURNING *;
-- name: UpdateLearning :one
UPDATE experiment_learnings SET
    hypothesis =sqlc.arg('hypothesis'),
    reason = sqlc.arg('reason'),
    metric_id = sqlc.arg('metric_id'),
    result = sqlc.arg('result'),
    action = sqlc.arg('action'),
    outcome = sqlc.arg('outcome'),
    insights = sqlc.narg('insights'),
    layer_id  = sqlc.arg('layer_id'),
    flag_key  = sqlc.arg('flag_key'),
    target = sqlc.narg('target'),
    updated_at = sqlc.arg('updated_at')
WHERE experiment_id = sqlc.arg('experiment_id')  RETURNING *;
-- name: CreateLearningSnapshot :one
INSERT INTO experiment_learnings_versions (id,experiment_id, changed_by, changed_at, config_snapshot, change_reason)
VALUES (sqlc.arg('id'),sqlc.arg('experiment_id'),
        sqlc.arg('changed_by'),
        sqlc.arg('changed_at'), sqlc.arg('config_snapshot'),
        sqlc.arg('change_reason')) RETURNING *;
-- name: GetLearningSnapshots :many
SELECT *
FROM experiment_learnings_versions
WHERE experiment_id = sqlc.arg('experiment_id')
  AND (changed_by = sqlc.narg('changed_by') OR sqlc.narg('changed_by') IS NULL)
ORDER BY changed_at DESC LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
-- name: GetLearningVersion :one
SELECT *
FROM experiment_learnings_versions
WHERE id = sqlc.arg('id') AND experiment_id = sqlc.arg('experiment_id')
ORDER BY changed_at DESC;
-- name: GetTotalLearningVersions :one
SELECT count(*)
FROM experiment_learnings_versions
WHERE experiment_id = sqlc.arg('experiment_id') AND id = sqlc.arg('id');
-- name: DeleteLearning :exec
DELETE FROM experiment_learnings
WHERE experiment_id = sqlc.arg('experiment_id');
-- name: GetLearningByExperimentID :one
SELECT
    el.*,
    COALESCE(array_agg(DISTINCT m.type) FILTER (WHERE m.type IS NOT NULL), '{}') ::text[]AS metric_types,
    COALESCE(
            json_agg(json_build_object(
                'metric_name', m.name,
                'metric_type', m.type,
                'metric_value', gi.metric_value,
                'threshold', gi.threshold,
                'action', gi.action,
                'variant_name', gi.variant_name,
                'triggered_at', gi.triggered_at
            ) ORDER BY gi.triggered_at ASC) FILTER (WHERE gi.id IS NOT NULL),
            '[]'::json
        )::jsonb AS guardrail_incidents
FROM experiment_learnings el
LEFT JOIN metrics m ON el.experiment_id = m.experiment_id
LEFT JOIN guardrail_incidents gi ON el.experiment_id = gi.experiment_id
WHERE el.experiment_id = sqlc.arg('experiment_id')
GROUP BY el.experiment_id;

-- name: GetCandidatesForSimilarity :many
SELECT
    el.*,
    COALESCE(array_agg(DISTINCT m.type) FILTER (WHERE m.type IS NOT NULL), '{}')::text[] AS metric_types,
    COALESCE(
        json_agg(json_build_object(
            'metric_name', m.name,
            'metric_type', m.type,
            'metric_value', gi.metric_value,
            'threshold', gi.threshold,
            'action', gi.action,
            'variant_name', gi.variant_name,
            'triggered_at', gi.triggered_at
        ) ORDER BY gi.triggered_at ASC) FILTER (WHERE gi.id IS NOT NULL),
        '[]'::json
    )::jsonb AS guardrail_incidents
FROM experiment_learnings el
LEFT JOIN metrics m ON el.experiment_id = m.experiment_id
LEFT JOIN guardrail_incidents gi ON el.experiment_id = gi.experiment_id
WHERE el.experiment_id != sqlc.arg('experiment_id')
GROUP BY el.experiment_id
ORDER BY el.created_at DESC
LIMIT sqlc.arg('limit');