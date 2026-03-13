package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type MetricRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewMetricRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *MetricRepository {
	return &MetricRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *MetricRepository) Create(ctx context.Context, metric *entities.Metric) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.CreateMetric(ctx, queries.CreateMetricParams{
		ID:                  UUIDToPgtypeUUID(metric.ID),
		Name:                metric.Name,
		Type:                string(metric.Type),
		NumeratorEvent:      StringToText(metric.NumeratorEvent),
		DenominatorEvent:    StringToText(metric.DenominatorEvent),
		ValueProperty:       StringToText(metric.ValueProperty),
		ExperimentID:        UUIDToPgtypeUUID(metric.ExperimentID),
		Percentile:          FloatToNumeric(metric.Percentile),
		RequiresAttribution: BoolToPgtypeBool(&metric.RequiresAttribution),
		CreatedAt:           TimeToPgtypeTimestampz(metric.CreatedAt),
		UpdatedAt:           TimeToPgtypeTimestampz(metric.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error creating metric: %s", err)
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
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	return nil
}

func (r *MetricRepository) GetByID(ctx context.Context, id, experimentID uuid.UUID) (*entities.Metric, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	event, err := r.queries.GetMetricByID(ctx, queries.GetMetricByIDParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experimentID),
	})
	if err != nil {
		log.Errorf("Error getting metric by ID: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "metric not found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}

	return fromSqlcMetric(event), nil
}

func (r *MetricRepository) GetByExperiment(ctx context.Context, experimentID uuid.UUID) ([]*entities.Metric, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	metrics, err := r.queries.GetMetricByExperiment(ctx, UUIDToPgtypeUUID(experimentID))
	if err != nil {
		log.Errorf("Error getting metric by experiment: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Metric{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.Metric, 0, len(metrics))
	for _, metric := range metrics {
		m := fromSqlcMetric(metric)
		results = append(results, m)
	}
	return results, nil
}

func (r *MetricRepository) GetAllMetrics(ctx context.Context) ([]*entities.Metric, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	metrics, err := r.queries.GetAllMetrics(ctx)
	if err != nil {
		log.Errorf("Error getting metrics: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Metric{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.Metric, 0, len(metrics))
	for _, metric := range metrics {
		m := fromSqlcMetric(metric)
		results = append(results, m)
	}
	return results, nil
}

func (r *MetricRepository) Update(ctx context.Context, metric *entities.Metric) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.UpdateMetric(ctx, queries.UpdateMetricParams{
		ID:                  UUIDToPgtypeUUID(metric.ID),
		ExperimentID:        UUIDToPgtypeUUID(metric.ExperimentID),
		Name:                metric.Name,
		Type:                string(metric.Type),
		NumeratorEvent:      StringToText(metric.NumeratorEvent),
		DenominatorEvent:    StringToText(metric.DenominatorEvent),
		ValueProperty:       StringToText(metric.ValueProperty),
		Percentile:          FloatToNumeric(metric.Percentile),
		RequiresAttribution: BoolToPgtypeBool(&metric.RequiresAttribution),
		UpdatedAt:           TimeToPgtypeTimestampz(metric.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error updating metric: %s", err)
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
				Message: "metric not found",
				Err:     entities.ErrNotFound,
			}
		}
		return &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}
	return nil
}

func (r *MetricRepository) Delete(ctx context.Context, id, experimentID uuid.UUID) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := r.queries.DeleteMetric(ctx, queries.DeleteMetricParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experimentID),
	})
	if err != nil {
		log.Errorf("Error deleting metric: %s", err)
		return &entities.DomainError{
			Message: "failed to delete event",
			Err:     err,
		}
	}
	return nil
}

func fromSqlcMetric(metric queries.Metric) *entities.Metric {
	return &entities.Metric{
		ID:                  uuid.MustParse(metric.ID.String()),
		Name:                metric.Name,
		Type:                entities.MetricType(metric.Type),
		NumeratorEvent:      metric.NumeratorEvent.String,
		DenominatorEvent:    metric.DenominatorEvent.String,
		ValueProperty:       metric.ValueProperty.String,
		ExperimentID:        uuid.MustParse(metric.ExperimentID.String()),
		Percentile:          NumericToFloat(metric.Percentile),
		RequiresAttribution: metric.RequiresAttribution.Bool,
		CreatedAt:           metric.CreatedAt.Time,
		UpdatedAt:           metric.UpdatedAt.Time,
	}
}
