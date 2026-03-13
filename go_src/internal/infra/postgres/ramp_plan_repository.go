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
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type RampPlanRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewRampPlanRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *RampPlanRepository {
	return &RampPlanRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *RampPlanRepository) Create(ctx context.Context, plan *entities.RampPlan) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	stagesJSON, err := json.Marshal(plan.Stages)
	if err != nil {
		log.Errorf("error marshalling stages: %v", err)
		return &entities.DomainError{
			Message: "error marshalling stages",
			Err:     err,
		}
	}
	//nolint:gosec
	_, err = r.queries.CreateRampPlan(ctx, queries.CreateRampPlanParams{
		ExperimentID:           UUIDToPgtypeUUID(plan.ExperimentID),
		Enabled:                BoolToPgtypeBool(&plan.Enabled),
		UserID:                 UUIDToPgtypeUUID(plan.UserID),
		Stages:                 stagesJSON,
		MetricID:               UUIDToPgtypeUUID(plan.MetricID),
		OnGuardrailFail:        string(plan.SafetyActions.OnGuardrailFail),
		OnGateFail:             string(plan.SafetyActions.OnGateFail),
		OnDqFail:               string(plan.SafetyActions.OnDQFail),
		MinExposuresTotal:      plan.DataReqs.MinExposuresTotal,
		MinExposuresPerVariant: plan.DataReqs.MinExposuresPerVariant,
		MinMinutesOnStage:      int32(plan.DataReqs.MinSecondsOnStage),
		CurrentStage:           IntToPgtypeInt4(plan.CurrentStage),
		StageStartedAt:         TimeToPgtypeTimestamptz(plan.StageStartedAt),
		CreatedAt:              TimeToPgtypeTimestampz(plan.CreatedAt),
		UpdatedAt:              TimeToPgtypeTimestampz(plan.UpdatedAt),
	})
	if err != nil {
		log.Errorf("error creating ramp plan: %v", err)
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
			Message: "error creating ramp plan",
			Err:     err,
		}
	}
	return err
}

func (r *RampPlanRepository) UpdateRampPlan(ctx context.Context, plan *entities.RampPlan) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	stagesJSON, err := json.Marshal(plan.Stages)
	if err != nil {
		log.Errorf("error marshalling stages: %v", err)
		return &entities.DomainError{
			Message: "error marshalling stages",
			Err:     err,
		}
	}
	//nolint:gosec
	_, err = r.queries.UpdateRampPlan(ctx, queries.UpdateRampPlanParams{
		ExperimentID:           UUIDToPgtypeUUID(plan.ExperimentID),
		Enabled:                BoolToPgtypeBool(&plan.Enabled),
		Status:                 string(plan.Status),
		Stages:                 stagesJSON,
		MetricID:               UUIDToPgtypeUUID(plan.MetricID),
		OnGuardrailFail:        string(plan.SafetyActions.OnGuardrailFail),
		OnGateFail:             string(plan.SafetyActions.OnGateFail),
		OnDqFail:               string(plan.SafetyActions.OnDQFail),
		MinExposuresTotal:      plan.DataReqs.MinExposuresTotal,
		MinExposuresPerVariant: plan.DataReqs.MinExposuresPerVariant,
		MinMinutesOnStage:      int32(plan.DataReqs.MinSecondsOnStage),
		CurrentStage:           IntToPgtypeInt4(plan.CurrentStage),
		StageStartedAt:         TimeToPgtypeTimestamptz(plan.StageStartedAt),
		UpdatedAt:              TimeToPgtypeTimestampz(plan.UpdatedAt),
	})
	if err != nil {
		log.Errorf("error creating ramp plan: %v", err)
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
			Message: "error creating ramp plan",
			Err:     err,
		}
	}
	return err
}

func (r *RampPlanRepository) GetByExperimentID(ctx context.Context, experimentID uuid.UUID) (*entities.RampPlan, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	rampPlan, err := r.queries.GetRampPlayByExperimentID(ctx, UUIDToPgtypeUUID(experimentID))
	if err != nil {
		log.Errorf("error getting ramp plan by experiment id: %v", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "error getting ramp plan by experiment id",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "error getting ramp plan by experiment id",
			Err:     err,
		}
	}
	return fromSqlcRampPlan(rampPlan)
}

func fromSqlcRampPlan(rampPlan queries.RampPlan) (*entities.RampPlan, error) {
	var stages []entities.RampStage
	err := json.Unmarshal(rampPlan.Stages, &stages)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "error marshalling stages",
			Err:     err,
		}
	}
	var stageStartedAt *time.Time
	if rampPlan.StageStartedAt.Valid {
		stageStartedAt = &rampPlan.StageStartedAt.Time
	}

	return &entities.RampPlan{
		ExperimentID: uuid.MustParse(rampPlan.ExperimentID.String()),
		Enabled:      rampPlan.Enabled.Bool,
		Status:       entities.RampPlanStatus(rampPlan.Status),
		Stages:       stages,
		UserID:       uuid.MustParse(rampPlan.UserID.String()),
		MetricID:     uuid.MustParse(rampPlan.MetricID.String()),
		SafetyActions: entities.RampSafetyAction{
			OnGuardrailFail: entities.GuardrailAction(rampPlan.OnGuardrailFail),
			OnGateFail:      entities.GuardrailAction(rampPlan.OnGateFail),
			OnDQFail:        entities.GuardrailAction(rampPlan.OnDqFail),
		},
		DataReqs: entities.RampDataRequirements{
			MinExposuresTotal:      rampPlan.MinExposuresTotal,
			MinExposuresPerVariant: rampPlan.MinExposuresPerVariant,
			MinSecondsOnStage:      int(rampPlan.MinMinutesOnStage),
		},
		CurrentStage:   int(rampPlan.CurrentStage.Int32),
		StageStartedAt: stageStartedAt,
		CreatedAt:      rampPlan.CreatedAt.Time,
		UpdatedAt:      rampPlan.UpdatedAt.Time,
	}, nil
}

func (r *RampPlanRepository) GetPlans(ctx context.Context, enabled *bool, status entities.RampPlanStatus, experimentStatus entities.Status) ([]*entities.RampPlan, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	rampPlans, err := r.queries.GetPlans(ctx, queries.GetPlansParams{
		Enabled:          BoolToPgtypeBool(enabled),
		Status:           StringToText(string(status)),
		ExperimentStatus: StringToText(string(experimentStatus)),
	})
	if err != nil {
		log.Warnf("error getting active plans: %v", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.RampPlan{}, nil
		}
		return nil, &entities.DomainError{
			Message: "error getting active plans",
			Err:     err,
		}
	}

	var plans []*entities.RampPlan
	for _, plan := range rampPlans {
		rampPlan, err := fromSqlcRampPlanRow(plan)
		if err != nil {
			log.Warnf("error getting active plan: %v", err)
			return nil, err
		}
		plans = append(plans, rampPlan)
	}
	return plans, nil
}

func fromSqlcRampPlanRow(rampPlan queries.GetPlansRow) (*entities.RampPlan, error) {
	var stages []entities.RampStage
	err := json.Unmarshal(rampPlan.Stages, &stages)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "error marshalling stages",
			Err:     err,
		}
	}
	var stageStartedAt *time.Time
	if rampPlan.StageStartedAt.Valid {
		stageStartedAt = &rampPlan.StageStartedAt.Time
	}

	return &entities.RampPlan{
		ExperimentID: uuid.MustParse(rampPlan.ExperimentID.String()),
		Enabled:      rampPlan.Enabled.Bool,
		Status:       entities.RampPlanStatus(rampPlan.Status),
		Stages:       stages,
		UserID:       uuid.MustParse(rampPlan.UserID.String()),
		MetricID:     uuid.MustParse(rampPlan.MetricID.String()),
		SafetyActions: entities.RampSafetyAction{
			OnGuardrailFail: entities.GuardrailAction(rampPlan.OnGuardrailFail),
			OnGateFail:      entities.GuardrailAction(rampPlan.OnGateFail),
			OnDQFail:        entities.GuardrailAction(rampPlan.OnDqFail),
		},
		DataReqs: entities.RampDataRequirements{
			MinExposuresTotal:      rampPlan.MinExposuresTotal,
			MinExposuresPerVariant: rampPlan.MinExposuresPerVariant,
			MinSecondsOnStage:      int(rampPlan.MinMinutesOnStage),
		},
		CurrentStage:   int(rampPlan.CurrentStage.Int32),
		StageStartedAt: stageStartedAt,
		CreatedAt:      rampPlan.CreatedAt.Time,
		UpdatedAt:      rampPlan.UpdatedAt.Time,
	}, nil
}

func (r *RampPlanRepository) UpdateCurrentStage(ctx context.Context, rampPlan *entities.RampPlan) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.UpdateCurrentStage(ctx, queries.UpdateCurrentStageParams{
		ExperimentID:   UUIDToPgtypeUUID(rampPlan.ExperimentID),
		CurrentStage:   IntToPgtypeInt4(rampPlan.CurrentStage),
		StageStartedAt: TimeToPgtypeTimestamptz(rampPlan.StageStartedAt),
		UpdatedAt:      TimeToPgtypeTimestampz(rampPlan.UpdatedAt),
	})
	if err != nil {
		log.Errorf("error updating current stage: %v", err)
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
			Message: err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *RampPlanRepository) UpdateRampPlanStatus(ctx context.Context, rampPlan *entities.RampPlan) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.UpdateRampPlanStatus(ctx, queries.UpdateRampPlanStatusParams{
		ExperimentID: UUIDToPgtypeUUID(rampPlan.ExperimentID),
		Enabled:      BoolToPgtypeBool(&rampPlan.Enabled),
		Status:       string(rampPlan.Status),
		UpdatedAt:    TimeToPgtypeTimestampz(rampPlan.UpdatedAt),
	})
	if err != nil {
		log.Errorf("error updating current stage: %v", err)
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
			Message: err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *RampPlanRepository) RecordDecision(ctx context.Context, decision *entities.RampDecision) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	_, err := r.queries.RecordDecision(ctx, queries.RecordDecisionParams{
		ID:             UUIDToPgtypeUUID(decision.ID),
		ExperimentID:   UUIDToPgtypeUUID(decision.ExperimentID),
		StageFrom:      int32(decision.StageFrom),
		StageTo:        IntPToPgtypeInt4(decision.StageTo),
		Action:         decision.Action,
		Reason:         decision.Reason,
		MetricID:       UUIDToPgtypeUUID(decision.MetricID),
		MetricValue:    FloatToNumeric(decision.MetricValue),
		DecidedBy:      decision.DecidedBy,
		ManualOperator: UUIDPToPgtypeUUID(decision.ManualOperator),
		DecidedAt:      TimeToPgtypeTimestampz(decision.DecidedAt),
	})
	if err != nil {
		log.Errorf("error updating current stage: %v", err)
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
			Message: err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *RampPlanRepository) GetDecisions(ctx context.Context, experimentID uuid.UUID) ([]*entities.RampDecision, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	decisions, err := r.queries.GetDecisions(ctx, UUIDToPgtypeUUID(experimentID))
	if err != nil {
		log.Errorf("error getting decisions: %v", err)
		if errors.Is(err, sql.ErrNoRows) {
			return []*entities.RampDecision{}, nil
		}
		return nil, err
	}
	var res []*entities.RampDecision
	for _, decision := range decisions {
		res = append(res, fromSqlcDecision(decision))
	}
	return res, nil
}

func fromSqlcDecision(decision queries.RampDecision) *entities.RampDecision {
	var stageTo *int
	if decision.StageTo.Valid {
		temp := int(decision.StageTo.Int32)
		stageTo = &temp
	}
	var manualOperator *uuid.UUID
	if decision.ManualOperator.Valid {
		temp := uuid.MustParse(decision.ManualOperator.String())
		manualOperator = &temp
	}
	//nolint:gosec
	id, _ := uuid.Parse(decision.ID.String())
	//nolint:gosec
	expID, _ := uuid.Parse(decision.ExperimentID.String())
	//nolint:gosec
	metricID, _ := uuid.Parse(decision.MetricID.String())

	return &entities.RampDecision{
		ID:             id,
		ExperimentID:   expID,
		MetricID:       metricID,
		MetricValue:    NumericToFloat(decision.MetricValue),
		DecidedBy:      decision.DecidedBy,
		StageFrom:      int(decision.StageFrom),
		StageTo:        stageTo,
		Action:         decision.Action,
		Reason:         decision.Reason,
		DecidedAt:      decision.DecidedAt.Time,
		ManualOperator: manualOperator,
	}
}
