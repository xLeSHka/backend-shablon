package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type ApprovalGroupRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewApprovalGroupRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *ApprovalGroupRepository {
	return &ApprovalGroupRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *ApprovalGroupRepository) RemoveApproversFromGroup(ctx context.Context, experimenterID uuid.UUID, approverIDs []uuid.UUID) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	approvers := queries.RemoveApproversFromGroupParams{
		ExperimenterID: UUIDToPgtypeUUID(experimenterID),
		ApproverID:     make([]pgtype.UUID, 0, len(approverIDs)),
	}
	for _, approver := range approverIDs {
		approvers.ApproverID = append(approvers.ApproverID, UUIDToPgtypeUUID(approver))
	}
	err := r.queries.RemoveApproversFromGroup(ctx, approvers)
	if err != nil {
		log.Errorf("remove approvers from group failed: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "failed to add approvers to group",
			Err:     err,
		}
	}
	return nil
}

func (r *ApprovalGroupRepository) UpdateApprovalGroup(ctx context.Context, approvalGroup *entities.ApprovalGroup) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	_, err := r.queries.UpdateApprovalGroup(ctx, queries.UpdateApprovalGroupParams{
		ExperimenterID:    UUIDToPgtypeUUID(approvalGroup.ExperimenterID),
		ApprovalThreshold: int32(approvalGroup.ApprovalThreshold),
		UpdatedAt:         TimeToPgtypeTimestampz(approvalGroup.UpdatedAt),
	})
	if err != nil {
		log.Errorf("update approval group failed: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "failed to update approval group",
				Err:     entities.ErrNotFound,
			}
		}
		return &entities.DomainError{
			Message: "failed to update approval group",
			Err:     err,
		}
	}
	return nil
}

func (r *ApprovalGroupRepository) CreateDecision(ctx context.Context, experimentApproval *entities.ExperimentApprove, experiment, experimentSnapshot *entities.Experiment) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tx *queries.Queries) error {
		if experiment.Status != experimentSnapshot.Status {
			snapshotJSON, err := json.Marshal(experiment)
			if err != nil {
				return err
			}
			//nolint:gosec
			_, err = tx.CreateExperimentSnapshot(ctx, queries.CreateExperimentSnapshotParams{
				ID:             UUIDToPgtypeUUID(uuid.New()),
				ExperimentID:   UUIDToPgtypeUUID(experiment.ID),
				Version:        int32(experiment.Version),
				ChangedBy:      UUIDToPgtypeUUID(experimentApproval.ApproverID),
				ChangedAt:      TimeToPgtypeTimestampz(experiment.UpdatedAt),
				ConfigSnapshot: snapshotJSON,
				ChangeReason:   StringToText(experimentApproval.Comment),
				Status:         string(experiment.Status),
			})
			if err != nil {
				return err
			}
			//nolint:gosec
			_, err = tx.UpdateExperiment(ctx, queries.UpdateExperimentParams{
				ID:              UUIDToPgtypeUUID(experiment.ID),
				Name:            experiment.Name,
				Targeting:       StringToText(experiment.TargetingRules),
				Version:         int32(experiment.Version),
				Seed:            experiment.Salt,
				Status:          string(experiment.Status),
				AudiencePercent: int32(experiment.AudiencePct),
				UpdatedAt:       TimeToPgtypeTimestampz(experiment.UpdatedAt),
			})
			if err != nil {
				return err
			}
		}
		_, err := tx.GetApprovalGroup(ctx, UUIDToPgtypeUUID(experimentApproval.ExperimenterID))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "failed to create approval group",
				Err:     err,
			}
		}
		if errors.Is(err, pgx.ErrNoRows) {
			//nolint:gosec
			_, err = tx.CreateApprovalGroup(ctx, queries.CreateApprovalGroupParams{
				ExperimenterID:    UUIDToPgtypeUUID(experimentApproval.ExperimenterID),
				ApprovalThreshold: int32(1),
				CreatedAt:         TimeToPgtypeTimestampz(time.Now()),
				UpdatedAt:         TimeToPgtypeTimestampz(time.Now()),
			})
			if err != nil {
				return &entities.DomainError{
					Message: "failed to create approval group",
					Err:     err,
				}
			}
			_, err = tx.AddApproversToGroup(ctx, []queries.AddApproversToGroupParams{
				{
					ExperimenterID: UUIDToPgtypeUUID(experimentApproval.ExperimenterID),
					ApproverID:     UUIDToPgtypeUUID(experimentApproval.ApproverID),
				},
			})
			if err != nil {
				return &entities.DomainError{
					Message: "failed to create approval group",
					Err:     err,
				}
			}
		}

		//nolint:gosec
		_, err = tx.CreateDecision(ctx, queries.CreateDecisionParams{
			ExperimentID:   UUIDToPgtypeUUID(experimentApproval.ExperimentID),
			ExperimenterID: UUIDToPgtypeUUID(experimentApproval.ExperimenterID),
			ApproverID:     UUIDToPgtypeUUID(experimentApproval.ApproverID),
			CreatedAt:      TimeToPgtypeTimestampz(experimentApproval.CreatedAt),
			Comment:        StringToText(experimentApproval.Comment),
			Version:        int32(experimentApproval.Version),
			Decision:       string(experimentApproval.Decision),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23502" {
					return &entities.DomainError{
						Message: "required record not exists",
						Err:     entities.ErrNotFound,
					}
				}
				if pgErr.Code == "23503" {
					return &entities.DomainError{
						Message: "required record not exists",
						Err:     entities.ErrNotFound,
					}
				}
				if pgErr.Code == "23505" {
					return &entities.DomainError{
						Message: "duplicate key value violates unique constraint",
						Err:     entities.ErrAlreadyExists,
					}
				}
			}
			return &entities.DomainError{
				Message: "failed to add approvers to group",
				Err:     err,
			}
		}

		return nil
	})
	if err != nil {
		log.Errorf("failed to add approval group: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "failed to add approvers to group",
			Err:     err,
		}
	}
	return nil
}

func (r *ApprovalGroupRepository) AddApproversToGroup(ctx context.Context, experimenterID uuid.UUID, approverIDs []uuid.UUID) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	approvers := make([]queries.AddApproversToGroupParams, 0, len(approverIDs))
	for _, approver := range approverIDs {
		approvers = append(approvers, queries.AddApproversToGroupParams{
			ExperimenterID: UUIDToPgtypeUUID(experimenterID),
			ApproverID:     UUIDToPgtypeUUID(approver),
		})
	}
	_, err := r.queries.AddApproversToGroup(ctx, approvers)
	if err != nil {
		log.Errorf("failed to add approvers to group: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "failed to add approvers to group",
			Err:     err,
		}
	}
	return nil
}

func (r *ApprovalGroupRepository) CreateApprovalGroup(ctx context.Context, approvalGroup *entities.ApprovalGroup) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tx *queries.Queries) error {
		//nolint:gosec
		_, err := tx.CreateApprovalGroup(ctx, queries.CreateApprovalGroupParams{
			ExperimenterID:    UUIDToPgtypeUUID(approvalGroup.ExperimenterID),
			ApprovalThreshold: int32(approvalGroup.ApprovalThreshold),
			CreatedAt:         TimeToPgtypeTimestampz(approvalGroup.CreatedAt),
			UpdatedAt:         TimeToPgtypeTimestampz(approvalGroup.UpdatedAt),
		})
		if err != nil {
			return err
		}
		approvers := make([]queries.AddApproversToGroupParams, 0, len(approvalGroup.Approvers))
		for _, approver := range approvalGroup.Approvers {
			approvers = append(approvers, queries.AddApproversToGroupParams{
				ExperimenterID: UUIDToPgtypeUUID(approvalGroup.ExperimenterID),
				ApproverID:     UUIDToPgtypeUUID(approver),
			})
		}
		_, err = tx.AddApproversToGroup(ctx, approvers)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf("failed to create approval group: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return &entities.DomainError{
			Message: "error adding approval group",
			Err:     err,
		}
	}
	return nil
}

func (r *ApprovalGroupRepository) GetAllDecisions(ctx context.Context, experimentID, approverID, experimenterID uuid.UUID, version int, decision entities.Status, filter entities.PaginationFilter) ([]entities.ExperimentApprove, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	decisions, err := r.queries.GetAllDecisions(ctx, queries.GetAllDecisionsParams{
		ExperimenterID: UUIDToPgtypeUUID(experimenterID),
		ExperimentID:   UUIDToPgtypeUUID(experimentID),
		ApproverID:     UUIDToPgtypeUUID(approverID),
		Decision:       StringToText(string(decision)),
		Version:        IntToPgtypeInt4(version),
		Offset:         int32(filter.Offset * filter.Limit),
		Limit:          int32(filter.Limit),
	})
	if err != nil {
		log.Errorf("failed to get all decisions: %s", err)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, &entities.DomainError{
			Message: "error getting all decisions",
			Err:     err,
		}
	}
	res := make([]entities.ExperimentApprove, 0, len(decisions))
	for _, decision := range decisions {
		res = append(res, entities.ExperimentApprove{
			ExperimentID: uuid.MustParse(decision.ExperimentID.String()),
			ApproverID:   uuid.MustParse(decision.ApproverID.String()),
			Version:      int(decision.Version),
			Decision:     entities.Status(decision.Decision),
			Comment:      decision.Comment.String,
			CreatedAt:    decision.CreatedAt.Time,
		})
	}
	return res, nil
}

func (r *ApprovalGroupRepository) GetApproveCount(ctx context.Context, experimentID uuid.UUID, version int, decision entities.Status) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	count, err := r.queries.GetApproveCount(ctx, queries.GetApproveCountParams{
		ExperimentID: UUIDToPgtypeUUID(experimentID),
		Version:      int32(version),
		Decision:     string(decision),
	})
	if err != nil {
		log.Errorf("failed to get approve count: %s", err)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "error getting approve count",
			Err:     err,
		}
	}
	return count, nil
}

type Approver struct {
	ExperimenterID uuid.UUID `json:"experimenter_id"`
	ApproverID     uuid.UUID `json:"approver_id"`
}

func (r *ApprovalGroupRepository) GetApprovalGroup(ctx context.Context, experimenterID uuid.UUID) (*entities.ApprovalGroup, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}

	group, err := r.queries.GetApprovalGroup(ctx, UUIDToPgtypeUUID(experimenterID))
	if err != nil {
		log.Errorf("failed to get approval group: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "approval group not found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "error getting approval group",
			Err:     err,
		}
	}

	var approvers []Approver
	if err = json.Unmarshal(group.Approvers, &approvers); err != nil {
		log.Errorf("failed to unmarshal approvers: %s", err)
		return nil, &entities.DomainError{
			Message: "error unmarshalling approvers",
			Err:     err,
		}
	}
	apps := make([]uuid.UUID, 0, len(approvers))
	for _, a := range approvers {
		apps = append(apps, a.ApproverID)
	}
	return &entities.ApprovalGroup{
		ExperimenterID:    experimenterID,
		ApprovalThreshold: int(group.ApprovalThreshold),
		Approvers:         apps,
		CreatedAt:         group.CreatedAt.Time,
		UpdatedAt:         group.UpdatedAt.Time,
	}, nil
}
