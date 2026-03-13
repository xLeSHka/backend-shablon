-- name: CreateApprovalGroup :one
INSERT INTO experimenter_approval_group (experimenter_id, approval_threshold, created_at, updated_at)
VALUES (sqlc.arg('experimenter_id'), sqlc.arg('approval_threshold'), sqlc.arg('created_at'),
        sqlc.arg('updated_at')) RETURNING *;
-- name: AddApproversToGroup :copyfrom
INSERT INTO experimenter_allowed_approvers (experimenter_id, approver_id)
VALUES ($1, $2);
-- name: RemoveApproversFromGroup :exec
DELETE
FROM experimenter_allowed_approvers
WHERE experimenter_id = sqlc.arg('experimenter_id') AND approver_id = any(sqlc.arg('approver_id')::uuid[]);
-- name: CreateDecision :one
INSERT INTO experiment_decisions (experiment_id, experimenter_id, approver_id, version, decision, comment, created_at)
VALUES (sqlc.arg('experiment_id'), sqlc.arg('experimenter_id'), sqlc.arg('approver_id'), sqlc.arg('version'),
        sqlc.arg('decision'), sqlc.arg('comment'), sqlc.arg('created_at')) RETURNING *;
-- name: UpdateApprovalGroup :one
UPDATE experimenter_approval_group
SET approval_threshold = sqlc.arg('approval_threshold'),
    updated_at         = sqlc.arg('updated_at')
WHERE experimenter_id = sqlc.arg('experimenter_id') RETURNING *;
-- name: GetApproveCount :one
SELECT count(*)
FROM experiment_decisions
WHERE experiment_id = sqlc.arg('experiment_id')
  AND version = sqlc.arg('version')
  AND decision = sqlc.arg('decision');
-- name: GetApprovalGroup :one
SELECT ag.*,
       COALESCE(
          json_agg(
              json_build_object(
                  'experimenter_id', ap.experimenter_id,
                  'approver_id', ap.approver_id
              )
          ) FILTER (WHERE ap.approver_id IS NOT NULL),
          '[]'
      )::jsonb AS approvers
FROM experimenter_approval_group ag
         LEFT JOIN experimenter_allowed_approvers ap ON ag.experimenter_id = ap.experimenter_id
WHERE ag.experimenter_id = sqlc.arg('experimenter_id')
GROUP BY ag.experimenter_id
ORDER BY ag.created_at DESC;
-- name: GetAllDecisions :many
SELECT *
FROM experiment_decisions
WHERE
    (experiment_id = sqlc.narg('experiment_id') OR sqlc.narg('experiment_id') IS NULL)
    AND (approver_id = sqlc.narg('approver_id') OR sqlc.narg('approver_id') IS NULL)
    AND (experimenter_id = sqlc.narg('experimenter_id') OR sqlc.narg('experimenter_id') IS NULL)
    AND (decision = sqlc.narg('decision') OR sqlc.narg('decision') IS NULL)
    AND (version = sqlc.narg('version') OR sqlc.narg('version') IS NULL)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');