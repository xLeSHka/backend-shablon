package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/domain/repositories"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type ExperimentRepository struct {
	pgxpool             *pgxpool.Pool
	queries             *queries.Queries
	guardrailRepository repositories.GuardrailRepository
	metricRepository    repositories.MetricRepository
	logger              *logger.Logger
}

func NewExperimentRepository(pgxpool *pgxpool.Pool, logger *logger.Logger, guardrailRepository repositories.GuardrailRepository, metricRepository repositories.MetricRepository) *ExperimentRepository {
	return &ExperimentRepository{
		pgxpool:             pgxpool,
		queries:             queries.New(pgxpool),
		guardrailRepository: guardrailRepository,
		logger:              logger,
		metricRepository:    metricRepository,
	}
}

func (r *ExperimentRepository) Create(ctx context.Context, experiment *entities.Experiment) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	err := ExecInTx(ctx, r.pgxpool, func(tq *queries.Queries) error {
		//nolint:gosec
		_, err := r.queries.CreateExperiment(ctx, queries.CreateExperimentParams{
			ID:              UUIDToPgtypeUUID(experiment.ID),
			Description:     StringToText(experiment.Description),
			OwnerID:         UUIDToPgtypeUUID(experiment.OwnerID),
			Name:            experiment.Name,
			FlagKey:         experiment.FlagKey,
			Status:          string(experiment.Status),
			Seed:            experiment.Salt,
			Version:         int32(experiment.Version),
			Targeting:       StringToText(experiment.TargetingRules),
			LayerID:         StringToText(experiment.LayerID),
			LayerStart:      IntToPgtypeInt4(experiment.LayerStart),
			LayerEnd:        IntToPgtypeInt4(experiment.LayerEnd),
			AudiencePercent: int32(experiment.AudiencePct),
			CreatedAt:       TimeToPgtypeTimestampz(experiment.CreatedAt),
			UpdatedAt:       TimeToPgtypeTimestampz(experiment.UpdatedAt),
		})
		if err != nil {
			return err
		}
		snapshotJSON, err := json.Marshal(experiment)
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.CreateExperimentSnapshot(ctx, queries.CreateExperimentSnapshotParams{
			ID:             UUIDToPgtypeUUID(uuid.New()),
			ExperimentID:   UUIDToPgtypeUUID(experiment.ID),
			Version:        int32(experiment.Version),
			ChangedBy:      UUIDToPgtypeUUID(experiment.OwnerID),
			ChangedAt:      TimeToPgtypeTimestampz(experiment.UpdatedAt),
			ConfigSnapshot: snapshotJSON,
			ChangeReason:   StringToText(""),
			Status:         string(experiment.Status),
		})
		if err != nil {
			return err
		}
		variantsParams := []queries.BulkInsertVariantsParams{}
		for _, v := range experiment.Variants {
			valJSON, err := json.Marshal(v.Value)
			if err != nil {
				return &entities.DomainError{
					Message: "Failed to marshal variant value",
					Err:     entities.ErrInvalidValue,
				}
			}
			//nolint:gosec
			variantsParams = append(variantsParams, queries.BulkInsertVariantsParams{
				ID:           UUIDToPgtypeUUID(v.ID),
				ExperimentID: UUIDToPgtypeUUID(experiment.ID),
				Name:         v.Name,
				Value:        valJSON,
				Weight:       int32(v.Weight),
				IsControl:    BoolToPgtypeBool(&v.IsControl),
			})
		}
		if _, err := tq.BulkInsertVariants(ctx, variantsParams); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Errorf("Error creating experiment: %s", err)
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
		var domainErr *entities.DomainError
		if errors.As(err, &domainErr) {
			return &entities.DomainError{
				Message: "failed marshal variant value",
				Err:     entities.ErrInvalidValue,
			}
		}
		return &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	return nil
}

func (r *ExperimentRepository) GetActiveWithGuardrails(ctx context.Context) ([]*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	experiments, err := r.queries.GetAllActiveExperimentsWithVariants(ctx)
	if err != nil {
		log.Errorf("Error getting active experiments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "no experiments with guardrail found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "Failed to get active experiments",
			Err:     err,
		}
	}
	res := make([]*entities.Experiment, 0, len(experiments))
	for _, experiment := range experiments {
		//nolint:gosec
		expr := &entities.Experiment{
			ID:             uuid.MustParse(experiment.ID.String()),
			OwnerID:        uuid.MustParse(experiment.OwnerID.String()),
			FlagKey:        experiment.FlagKey,
			Name:           experiment.Name,
			Status:         entities.Status(experiment.Status),
			Description:    experiment.Description.String,
			Salt:           experiment.Seed,
			Version:        int(experiment.Version),
			LayerID:        experiment.LayerID.String,
			LayerStart:     int(experiment.LayerStart.Int32),
			LayerEnd:       int(experiment.LayerEnd.Int32),
			AudiencePct:    int(experiment.AudiencePercent),
			TargetingRules: experiment.Targeting.String,
			CreatedAt:      experiment.CreatedAt.Time,
			UpdatedAt:      experiment.UpdatedAt.Time,
		}
		enabled := true
		guardrails, err := r.guardrailRepository.GetByExperiment(ctx, uuid.MustParse(experiment.ID.String()), &enabled)
		if err != nil {
			log.Errorf("Error getting guardrails: %s", err)
			return nil, err
		}
		expr.Guardrails = guardrails
		res = append(res, expr)
	}
	return res, nil
}

func (r *ExperimentRepository) RollbackToControl(ctx context.Context, experiment *entities.Experiment, userID uuid.UUID, reason string) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tq *queries.Queries) error {
		experimentSnapshot := *experiment
		experiment.Description = "Rolling back experiment"
		snapshotJSON, err := json.Marshal(experimentSnapshot)
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.CreateExperimentSnapshot(ctx, queries.CreateExperimentSnapshotParams{
			ID:             UUIDToPgtypeUUID(uuid.New()),
			ExperimentID:   UUIDToPgtypeUUID(experiment.ID),
			Version:        int32(experiment.Version),
			ChangedBy:      UUIDToPgtypeUUID(userID),
			ChangedAt:      TimeToPgtypeTimestampz(experiment.UpdatedAt),
			ConfigSnapshot: snapshotJSON,
			ChangeReason:   StringToText(reason),
			Status:         string(experiment.Status),
		})
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.UpdateExperiment(ctx, queries.UpdateExperimentParams{
			ID:              UUIDToPgtypeUUID(experiment.ID),
			Name:            experiment.Name,
			Targeting:       StringToText(experiment.TargetingRules),
			Version:         int32(experiment.Version),
			Seed:            experiment.Salt,
			Status:          string(experiment.Status),
			LayerID:         StringToText(experiment.LayerID),
			LayerStart:      IntToPgtypeInt4(experiment.LayerStart),
			LayerEnd:        IntToPgtypeInt4(experiment.LayerEnd),
			AudiencePercent: int32(experiment.AudiencePct),
			UpdatedAt:       TimeToPgtypeTimestampz(experiment.UpdatedAt),
		})
		if err != nil {
			return err
		}
		err = tq.UpdateVariant(ctx, queries.UpdateVariantParams{
			Weight:       0,
			ExperimentID: UUIDToPgtypeUUID(experiment.ID),
			IsControl:    pgtype.Bool{Valid: true, Bool: false},
		})
		if err != nil {
			return err
		}
		//nolint:gosec
		err = tq.UpdateVariant(ctx, queries.UpdateVariantParams{
			Weight:       int32(experiment.AudiencePct),
			ExperimentID: UUIDToPgtypeUUID(experiment.ID),
			IsControl:    pgtype.Bool{Valid: true, Bool: true},
		})
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf("Error rolling back experiment: %s", err)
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
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "not found",
				Err:     entities.ErrNotFound,
			}
		}
		return &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *ExperimentRepository) GetControlVariant(ctx context.Context, experimentID uuid.UUID) (*entities.Variant, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	version, err := r.queries.GetControlVariant(ctx, UUIDToPgtypeUUID(experimentID))
	if err != nil {
		log.Errorf("Error getting control variant: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "no control variant found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "Failed to get control variant",
			Err:     err,
		}
	}
	res := &entities.Variant{
		ID:        uuid.MustParse(experimentID.String()),
		Name:      version.Name,
		Weight:    int(version.Weight),
		IsControl: version.IsControl.Bool,
	}
	var value []byte
	if err := json.Unmarshal(version.Value, &value); err != nil {
		log.Errorf("Error unmarshaling control variant: %s", err)
		return nil, &entities.DomainError{
			Message: "Failed to unmarshal control variant",
			Err:     entities.ErrInvalidValue,
		}
	}
	res.Value = value
	return res, nil
}

func (r *ExperimentRepository) Update(ctx context.Context, experiment, experimentSnapshot *entities.Experiment, changedBy uuid.UUID, changeReason string) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := ExecInTx(ctx, r.pgxpool, func(tq *queries.Queries) error {
		snapshotJSON, err := json.Marshal(experiment)
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.CreateExperimentSnapshot(ctx, queries.CreateExperimentSnapshotParams{
			ID:             UUIDToPgtypeUUID(uuid.New()),
			ExperimentID:   UUIDToPgtypeUUID(experiment.ID),
			Version:        int32(experiment.Version),
			ChangedBy:      UUIDToPgtypeUUID(changedBy),
			ChangedAt:      TimeToPgtypeTimestampz(experiment.UpdatedAt),
			ConfigSnapshot: snapshotJSON,
			ChangeReason:   StringToText(changeReason),
			Status:         string(experiment.Status),
		})
		if err != nil {
			return err
		}
		//nolint:gosec
		_, err = tq.UpdateExperiment(ctx, queries.UpdateExperimentParams{
			ID:              UUIDToPgtypeUUID(experiment.ID),
			Name:            experiment.Name,
			Targeting:       StringToText(experiment.TargetingRules),
			Version:         int32(experiment.Version),
			Seed:            experiment.Salt,
			Status:          string(experiment.Status),
			LayerID:         StringToText(experiment.LayerID),
			LayerStart:      IntToPgtypeInt4(experiment.LayerStart),
			LayerEnd:        IntToPgtypeInt4(experiment.LayerEnd),
			AudiencePercent: int32(experiment.AudiencePct),
			UpdatedAt:       TimeToPgtypeTimestampz(experiment.UpdatedAt),
		})
		if err != nil {
			return err
		}
		if err := tq.DeleteVariants(ctx, UUIDToPgtypeUUID(experiment.ID)); err != nil {
			return err
		}
		variantsParams := []queries.BulkInsertVariantsParams{}
		for _, v := range experiment.Variants {
			valJSON, err := json.Marshal(v.Value)
			if err != nil {
				return &entities.DomainError{
					Message: "Failed to marshal variant value",
					Err:     entities.ErrInvalidValue,
				}
			}
			//nolint:gosec
			variantsParams = append(variantsParams, queries.BulkInsertVariantsParams{
				ID:           UUIDToPgtypeUUID(v.ID),
				ExperimentID: UUIDToPgtypeUUID(experiment.ID),
				Name:         v.Name,
				Value:        valJSON,
				Weight:       int32(v.Weight),
				IsControl:    BoolToPgtypeBool(&v.IsControl),
			})
		}
		if _, err := tq.BulkInsertVariants(ctx, variantsParams); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf("Error updating experiment: %s", err)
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

func (r *ExperimentRepository) GetActiveByKey(ctx context.Context, key string) (*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}

	experiment, err := r.queries.GetActiveByKey(ctx, key)
	if err != nil {
		log.Errorf("Error getting active experiment: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "experiment does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	variants, err := r.queries.GetExperimentVariants(ctx, experiment.ID)
	if err != nil {
		log.Errorf("Error getting active experiment: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "experiment variants does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}

	return fromSqlcExperiment(experiment, variants)
}

func (r *ExperimentRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	experiment, err := r.queries.GetExperimentByID(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting experiment: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "experiment does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	variants, err := r.queries.GetExperimentVariants(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting experiment: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "experiment variants does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}

	return fromSqlcExperiment(experiment, variants)
}

type ExperimentVariant struct {
	ID           pgtype.UUID     `json:"id"`
	ExperimentID pgtype.UUID     `json:"experiment_id"`
	Name         string          `json:"name"`
	Value        json.RawMessage `json:"value"`
	Weight       int             `json:"weight"`
	IsControl    pgtype.Bool     `json:"is_control"`
}

func (r *ExperimentRepository) GetActiveExperiments(ctx context.Context) ([]*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	experiments, err := r.queries.GetAllActiveExperimentsWithVariants(ctx)
	if err != nil {
		log.Errorf("Error getting active experiments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Experiment{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.Experiment, 0, len(experiments))
	for _, experiment := range experiments {
		variant := []ExperimentVariant{}
		err := json.Unmarshal(experiment.Variants, &variant)
		if err != nil {
			log.Errorf("Error unmarshaling experiment: %s", err)
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment variant",
				Err:     err,
			}
		}
		res, err := fromSqlcAllActive(experiment, variant)
		if err != nil {
			log.Errorf("Error getting active experiment: %s", err)
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

func (r *ExperimentRepository) GetAll(ctx context.Context, filter entities.PaginationFilter, status string) ([]*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	experiments, err := r.queries.GetAllExperimentsWithVariants(ctx, queries.GetAllExperimentsWithVariantsParams{
		Limit:  int32(filter.Limit),
		Offset: int32(filter.Limit * filter.Offset),
		Status: StringToText(status),
	})
	if err != nil {
		log.Errorf("Error getting experiments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Experiment{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.Experiment, 0, len(experiments))
	for _, experiment := range experiments {
		variant := []ExperimentVariant{}
		err := json.Unmarshal(experiment.Variants, &variant)
		if err != nil {
			log.Errorf("Error unmarshaling experiment: %s", err)
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment variant",
				Err:     err,
			}
		}
		res, err := fromSqlcAll(experiment, variant)
		if err != nil {
			log.Errorf("Error getting experiment: %s", err)
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

func (r *ExperimentRepository) GetAllTargetingFields(ctx context.Context) (*entities.TargetingField, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	targetingFields, err := r.queries.GetTargetingFields(ctx)
	if err != nil {
		log.Errorf("Error getting targeting fields: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.TargetingField{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get targeting fields",
			Err:     err,
		}
	}
	return fromSqlcTargeting(targetingFields)
}

func (r *ExperimentRepository) GetTotal(ctx context.Context) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	total, err := r.queries.GetTotalExperiments(ctx)
	if err != nil {
		log.Errorf("Error getting total experiments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "failed to get total experiments",
			Err:     err,
		}
	}
	return total, nil
}

func (r *ExperimentRepository) AddTargetingField(ctx context.Context, targetingField *entities.TargetingField) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	fields := make([]queries.BulkInsertTargetingFieldsParams, 0, len(targetingField.Fields))
	for k, v := range targetingField.Fields {
		fields = append(fields, queries.BulkInsertTargetingFieldsParams{
			Field:     k,
			FieldType: string(v),
		})
	}
	_, err := r.queries.BulkInsertTargetingFields(ctx, fields)
	if err != nil {
		log.Errorf("Error adding targeting fields: %s", err)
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
			Message: "failed to insert targeting fields",
			Err:     err,
		}
	}
	return nil
}

func (r *ExperimentRepository) RemoveTargetingField(ctx context.Context, fields []string) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := r.queries.DeleteTargetingFields(ctx, fields)
	if err != nil {
		log.Errorf("Error removing targeting fields: %s", err)
		return &entities.DomainError{
			Message: "failed to remove targeting fields",
			Err:     err,
		}
	}
	return nil
}

func (r *ExperimentRepository) GetAllExperimentVersions(ctx context.Context, experimentID, changedBy uuid.UUID) ([]*entities.ExperimentVersion, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	experiments, err := r.queries.GetExperimentSnapshots(ctx, queries.GetExperimentSnapshotsParams{
		ExperimentID: UUIDToPgtypeUUID(experimentID),
		ChangedBy:    UUIDToPgtypeUUID(changedBy),
	})
	if err != nil {
		log.Errorf("Error getting experiments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.ExperimentVersion{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.ExperimentVersion, 0, len(experiments))

	for _, experiment := range experiments {
		ver, err := fromSqlcToExperimentVersion(&experiment)
		if err != nil {
			log.Errorf("Error getting experiment version: %s", err)
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment version",
				Err:     err,
			}
		}

		results = append(results, ver)
	}
	return results, nil
}

func (r *ExperimentRepository) GetLayerSegments(ctx context.Context, layerID string, id uuid.UUID) ([]queries.GetLayerSegmentsRow, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	segments, err := r.queries.GetLayerSegments(ctx, queries.GetLayerSegmentsParams{
		LayerID: StringToText(layerID),
		ID:      UUIDToPgtypeUUID(id),
	})
	if err != nil {
		log.Errorf("Error getting layer segments: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []queries.GetLayerSegmentsRow{}, nil
		}
		return nil, err
	}
	return segments, nil
}

func (r *ExperimentRepository) GetExperimentVersion(ctx context.Context, id, experiment_id uuid.UUID) (*entities.ExperimentVersion, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	experiment, err := r.queries.GetExperimentVersion(ctx, queries.GetExperimentVersionParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experiment_id),
	})
	if err != nil {
		log.Errorf("Error getting experiment version: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "failed to get experiment version",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	return fromSqlcToExperimentVersion(&experiment)
}

func fromSqlcToExperimentVersion(version *queries.ExperimentVersion) (*entities.ExperimentVersion, error) {
	var expr entities.Experiment
	err := json.Unmarshal(version.ConfigSnapshot, &expr)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "failed to parse experiment version",
			Err:     err,
		}
	}
	return &entities.ExperimentVersion{
		ID:             uuid.MustParse(version.ID.String()),
		ExperimentID:   uuid.MustParse(version.ExperimentID.String()),
		Version:        int(version.Version),
		Status:         entities.Status(version.Status),
		ChangedBy:      uuid.MustParse(version.ChangedBy.String()),
		ChangedAt:      version.ChangedAt.Time,
		ChangeReason:   version.ChangeReason.String,
		ConfigSnapshot: expr,
	}, nil
}

func fromSqlcTargeting(targeting []queries.TargetingField) (*entities.TargetingField, error) {
	targetingFields := entities.TargetingField{Fields: make(map[string]entities.FieldType)}
	for _, field := range targeting {
		targetingFields.Fields[field.Field] = entities.FieldType(field.FieldType)
	}
	return &targetingFields, nil
}

func fromSqlcAllActive(experiment queries.GetAllActiveExperimentsWithVariantsRow, variants []ExperimentVariant) (*entities.Experiment, error) {
	vars := make([]*entities.Variant, 0, len(variants))
	for _, variant := range variants {
		var value interface{}
		err := json.Unmarshal(variant.Value, &value)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment variant",
				Err:     err,
			}
		}
		vars = append(vars, &entities.Variant{
			ID:        uuid.MustParse(variant.ID.String()),
			Name:      variant.Name,
			Value:     value,
			Weight:    variant.Weight,
			IsControl: variant.IsControl.Bool,
		})
	}
	return &entities.Experiment{
		ID:             uuid.MustParse(experiment.ID.String()),
		Name:           experiment.Name,
		OwnerID:        uuid.MustParse(experiment.OwnerID.String()),
		FlagKey:        experiment.FlagKey,
		Description:    experiment.Description.String,
		Variants:       vars,
		Status:         entities.Status(experiment.Status),
		Salt:           experiment.Seed,
		Version:        int(experiment.Version),
		LayerID:        experiment.LayerID.String,
		LayerEnd:       int(experiment.LayerEnd.Int32),
		LayerStart:     int(experiment.LayerStart.Int32),
		TargetingRules: experiment.Targeting.String,
		AudiencePct:    int(experiment.AudiencePercent),
		CreatedAt:      experiment.CreatedAt.Time,
		UpdatedAt:      experiment.UpdatedAt.Time,
	}, nil
}

func fromSqlcAll(experiment queries.GetAllExperimentsWithVariantsRow, variants []ExperimentVariant) (*entities.Experiment, error) {
	vars := make([]*entities.Variant, 0, len(variants))
	for _, variant := range variants {
		var value interface{}
		err := json.Unmarshal(variant.Value, &value)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment variant",
				Err:     err,
			}
		}
		vars = append(vars, &entities.Variant{
			ID:        uuid.MustParse(variant.ID.String()),
			Name:      variant.Name,
			Value:     value,
			Weight:    variant.Weight,
			IsControl: variant.IsControl.Bool,
		})
	}
	return &entities.Experiment{
		ID:             uuid.MustParse(experiment.ID.String()),
		Name:           experiment.Name,
		OwnerID:        uuid.MustParse(experiment.OwnerID.String()),
		FlagKey:        experiment.FlagKey,
		Description:    experiment.Description.String,
		Variants:       vars,
		Status:         entities.Status(experiment.Status),
		Salt:           experiment.Seed,
		Version:        int(experiment.Version),
		LayerID:        experiment.LayerID.String,
		LayerEnd:       int(experiment.LayerEnd.Int32),
		LayerStart:     int(experiment.LayerStart.Int32),
		TargetingRules: experiment.Targeting.String,
		AudiencePct:    int(experiment.AudiencePercent),
		CreatedAt:      experiment.CreatedAt.Time,
		UpdatedAt:      experiment.UpdatedAt.Time,
	}, nil
}

func fromSqlcExperiment(experiment queries.Experiment, variants []queries.ExperimentVariant) (*entities.Experiment, error) {
	res := &entities.Experiment{
		ID:             uuid.MustParse(experiment.ID.String()),
		FlagKey:        experiment.FlagKey,
		OwnerID:        uuid.MustParse(experiment.OwnerID.String()),
		Name:           experiment.Name,
		Description:    experiment.Description.String,
		Status:         entities.Status(experiment.Status),
		Salt:           experiment.Seed,
		Version:        int(experiment.Version),
		TargetingRules: experiment.Targeting.String,
		LayerID:        experiment.LayerID.String,
		LayerEnd:       int(experiment.LayerEnd.Int32),
		LayerStart:     int(experiment.LayerStart.Int32),
		AudiencePct:    int(experiment.AudiencePercent),
		CreatedAt:      experiment.CreatedAt.Time,
		UpdatedAt:      experiment.UpdatedAt.Time,
	}
	vars := make([]*entities.Variant, 0, len(variants))
	for _, v := range variants {
		var value interface{}
		err := json.Unmarshal(v.Value, &value)
		if err != nil {
			return nil, &entities.DomainError{
				Message: "failed to unmarshal experiment variant",
				Err:     err,
			}
		}
		vars = append(vars, &entities.Variant{
			ID:        uuid.MustParse(v.ID.String()),
			Name:      v.Name,
			Value:     value,
			Weight:    int(v.Weight),
			IsControl: v.IsControl.Bool,
		})
	}
	res.Variants = vars
	return res, nil
}
