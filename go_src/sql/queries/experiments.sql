-- name: CreateExperiment :one
INSERT INTO experiments (id, owner_id, flag_key, description, name, status, seed, version, targeting, layer_id,layer_start,layer_end,audience_percent,
                         created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('owner_id'), sqlc.arg('flag_key'), sqlc.narg('description'), sqlc.arg('name'),
        sqlc.arg('status'), sqlc.arg('seed'), sqlc.arg('version'), sqlc.arg('targeting'), sqlc.narg('layer_id'),
        sqlc.narg('layer_start'),sqlc.narg('layer_end'),sqlc.arg('audience_percent'),
        sqlc.arg('created_at'), sqlc.arg('updated_at')) RETURNING *;
-- name: UpdateExperiment :one
UPDATE experiments
SET description      = sqlc.narg('description'),
    name             = sqlc.arg('name'),
    status           = sqlc.arg('status'),
    seed             = sqlc.arg('seed'),
    version          = sqlc.arg('version'),
    targeting        = sqlc.arg('targeting'),
    layer_id = sqlc.narg('layer_id'),
    layer_start = sqlc.narg('layer_start'),
    layer_end = sqlc.narg('layer_end'),
    audience_percent = sqlc.arg('audience_percent'),
    updated_at       = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id') RETURNING *;
-- name: GetExperimentByID :one
SELECT *
FROM experiments
WHERE id = sqlc.arg('id');
-- name: GetAllActiveExperimentsWithVariants :many
SELECT e.*,
       COALESCE(
               json_agg(json_build_object(
                       'id', v.id,
                       'name', v.name,
                       'value', v.value,
                       'weight', v.weight,
                       'is_control', v.is_control
                        )) FILTER(WHERE v.id IS NOT NULL),
               '{}'
       ) ::jsonb AS variants
FROM experiments e
         LEFT JOIN experiment_variants v ON e.id = v.experiment_id
WHERE status = 'running'
GROUP BY e.id;
-- name: GetAllExperimentsWithVariants :many
SELECT e.*,
       COALESCE(
               json_agg(json_build_object(
                       'id', v.id,
                       'name', v.name,
                       'value', v.value,
                       'weight', v.weight,
                       'is_control', v.is_control
                        )) FILTER(WHERE v.id IS NOT NULL),
               '{}'
       ) ::jsonb AS variants
FROM experiments e
         LEFT JOIN experiment_variants v ON e.id = v.experiment_id
WHERE status = sqlc.narg('status')
   OR sqlc.narg('status') IS NULL
GROUP BY e.id
ORDER BY e.created_at DESC LIMIT sqlc.arg('limit')
OFFSET sqlc.arg('offset');
-- name: GetTotalExperiments :one
SELECT count(*)
FROM experiments;
-- name: BulkInsertVariants :copyfrom
INSERT INTO experiment_variants (id, experiment_id, name, value, weight, is_control)
VALUES ($1, $2, $3, $4, $5, $6);
-- name: DeleteVariants :exec
DELETE
FROM experiment_variants
WHERE experiment_id = sqlc.arg('experiment_id');
-- name: CreateExperimentSnapshot :one
INSERT INTO experiment_versions (id, experiment_id, version, changed_by, changed_at, config_snapshot, change_reason,
                                 status)
VALUES (sqlc.arg('id'), sqlc.arg('experiment_id'),
        sqlc.arg('version'), sqlc.arg('changed_by'),
        sqlc.arg('changed_at'), sqlc.arg('config_snapshot'),
        sqlc.arg('change_reason'), sqlc.arg('status')) RETURNING *;
-- name: GetExperimentSnapshots :many
SELECT *
FROM experiment_versions
WHERE experiment_id = sqlc.arg('experiment_id')
  AND (changed_by = sqlc.narg('changed_by') OR sqlc.narg('changed_by') IS NULL)
ORDER BY changed_at DESC;
-- name: GetExperimentVariants :many
SELECT *
FROM experiment_variants
WHERE experiment_id = sqlc.arg('experiment_id');
-- name: BulkInsertTargetingFields :copyfrom
INSERT INTO targeting_fields (field, field_type)
VALUES ($1, $2);
-- name: DeleteTargetingFields :exec
DELETE
FROM targeting_fields
WHERE field = any (sqlc.arg('fields')::text[]);
-- name: GetTargetingFields :many
SELECT *
FROM targeting_fields;
-- name: GetExperimentVersion :one
SELECT *
FROM experiment_versions
WHERE id = sqlc.arg('id')
  AND experiment_id = sqlc.arg('experiment_id')
ORDER BY changed_at DESC;
-- name: GetActiveByKey :one
SELECT *
FROM experiments
WHERE status = 'running'
  AND flag_key = sqlc.arg('flag_key');
-- name: GetLayerSegments :many
SELECT id, layer_start, layer_end
FROM experiments
WHERE layer_id = sqlc.arg('layer_id')
  AND status IN ('active', 'running')
AND (id != sqlc.narg('id') OR sqlc.narg('id') IS NULL)
ORDER BY layer_start ASC;
-- name: GetActiveWithGuardrails :many
SELECT DISTINCT *
FROM experiments e
         INNER JOIN guardrails g ON e.id = g.experiment_id
WHERE e.status = 'running'
ORDER BY e.created_at;
-- name: GetControlVariant :one
SELECT *
FROM experiment_variants
WHERE experiment_id = sqlc.arg('experiment_id')
  AND is_control = true;
-- name: RollbackToControl :exec
