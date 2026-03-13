-- name: CreateRampPlan :one
INSERT INTO ramp_plans (
    experiment_id, enabled, status,stages, metric_id,user_id,
    on_guardrail_fail,on_gate_fail,on_dq_fail,min_exposures_total,
    min_exposures_per_variant,min_minutes_on_stage,
    current_stage,  stage_started_at,
    created_at, updated_at
) VALUES (sqlc.arg('experiment_id'),sqlc.arg('enabled'),sqlc.arg('status'),
sqlc.arg('stages'),sqlc.arg('metric_id'),sqlc.arg('user_id'),sqlc.arg('on_guardrail_fail'),
sqlc.arg('on_gate_fail'),sqlc.arg('on_dq_fail'),sqlc.arg('min_exposures_total'),
sqlc.arg('min_exposures_per_variant'),sqlc.arg('min_minutes_on_stage'),
sqlc.arg('current_stage'),sqlc.narg('stage_started_at'),
sqlc.arg('created_at'),sqlc.arg('updated_at'))
RETURNING *;
-- name: GetRampPlayByExperimentID :one
SELECT * FROM ramp_plans
WHERE experiment_id = sqlc.arg('experiment_id');
-- name: GetPlans :many
SELECT  rp.experiment_id, rp.enabled, rp.status, rp.stages,rp.metric_id,rp.user_id, rp.on_guardrail_fail,
    rp.on_gate_fail,rp.on_dq_fail,rp.min_exposures_total,rp.min_exposures_per_variant,
    rp.min_minutes_on_stage,rp.current_stage,
    rp.stage_started_at,rp.created_at, rp.updated_at
FROM ramp_plans rp
JOIN experiments e ON e.id = rp.experiment_id
WHERE (rp.enabled = sqlc.narg('enabled') OR sqlc.narg('enabled') IS NULL)
AND (rp.status = sqlc.narg('status') OR sqlc.narg('status') IS NULL)
AND (e.status = sqlc.narg('experiment_status') OR sqlc.narg('experiment_status') IS NULL);
-- name: UpdateRampPlanStatus :one
UPDATE ramp_plans
SET
    enabled = sqlc.arg('enabled'),
    status = sqlc.arg('status'),
    updated_at = sqlc.arg('updated_at')
WHERE experiment_id = sqlc.arg('experiment_id') RETURNING *;
-- name: UpdateRampPlan :one
UPDATE ramp_plans
SET
    enabled = sqlc.arg('enabled'),
    status = sqlc.arg('status'),
    stages =  sqlc.arg('stages'),
    metric_id =  sqlc.arg('metric_id'),
    on_guardrail_fail = sqlc.arg('on_guardrail_fail'),
    on_gate_fail = sqlc.arg('on_gate_fail'),
    on_dq_fail = sqlc.arg('on_dq_fail'),
    min_exposures_per_variant = sqlc.arg('min_exposures_per_variant'),
    min_minutes_on_stage = sqlc.arg('min_minutes_on_stage'),
    min_exposures_total = sqlc.arg('min_exposures_total'),
    current_stage = sqlc.arg('current_stage'),
    stage_started_at = sqlc.narg('stage_started_at'),
    updated_at = sqlc.arg('updated_at')
WHERE experiment_id = sqlc.arg('experiment_id') RETURNING *;
-- name: UpdateCurrentStage :one
UPDATE ramp_plans
SET current_stage = sqlc.arg('current_stage'),
    stage_started_at =  sqlc.arg('stage_started_at'),
    updated_at =  sqlc.arg('updated_at')
WHERE experiment_id = sqlc.arg('experiment_id') RETURNING *;
-- name: RecordDecision :one
INSERT INTO ramp_decisions (
    id, experiment_id, stage_from, stage_to, action,
    reason, metric_id,metric_value, decided_by, manual_operator, decided_at
) VALUES (sqlc.arg('id'),sqlc.arg('experiment_id'),sqlc.arg('stage_from'),
  sqlc.narg('stage_to'),sqlc.arg('action'),sqlc.arg('reason'),
  sqlc.narg('metric_id'),sqlc.narg('metric_value'),sqlc.arg('decided_by'),
  sqlc.narg('manual_operator'),sqlc.arg('decided_at'))
RETURNING *;
-- name: GetDecisions :many
SELECT * FROM ramp_decisions
WHERE experiment_id = sqlc.arg('experiment_id')
ORDER BY decided_at DESC;