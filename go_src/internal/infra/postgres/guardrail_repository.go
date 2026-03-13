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

type GuardrailRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewGuardrailRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *GuardrailRepository {
	return &GuardrailRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *GuardrailRepository) Create(ctx context.Context, guardrail *entities.Guardrail) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.CreateGuardrail(ctx, queries.CreateGuardrailParams{
		ID:            UUIDToPgtypeUUID(guardrail.ID),
		ExperimentID:  UUIDToPgtypeUUID(guardrail.ExperimentID),
		Enabled:       guardrail.Enabled,
		MetricID:      UUIDToPgtypeUUID(guardrail.MetricID),
		UserID:        UUIDToPgtypeUUID(guardrail.UserID),
		Direction:     string(guardrail.Direction),
		Threshold:     FloatToNumeric(guardrail.Threshold),
		WindowSeconds: IntToPgtypeInt4(guardrail.WindowSeconds),
		Action:        string(guardrail.Action),
		CreatedAt:     TimeToPgtypeTimestampz(guardrail.CreatedAt),
		UpdatedAt:     TimeToPgtypeTimestampz(guardrail.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error creating guardrail: %s", err)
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

func (r *GuardrailRepository) GetByID(ctx context.Context, id, expID uuid.UUID) (*entities.Guardrail, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	guardrail, err := r.queries.GetGuardrailByID(ctx, queries.GetGuardrailByIDParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(expID),
	})
	if err != nil {
		log.Errorf("Error getting guardrail: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "no such guardrail",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}

	return &entities.Guardrail{
		ID:            uuid.MustParse(guardrail.ID.String()),
		ExperimentID:  uuid.MustParse(guardrail.ExperimentID.String()),
		MetricID:      uuid.MustParse(guardrail.MetricID.String()),
		Threshold:     NumericToFloat(guardrail.Threshold),
		Enabled:       guardrail.Enabled,
		UserID:        uuid.MustParse(guardrail.UserID.String()),
		WindowSeconds: int(guardrail.WindowSeconds),
		Action:        entities.GuardrailAction(guardrail.Action),
		Direction:     entities.GuardrailDirection(guardrail.Direction),
		Metric: &entities.Metric{
			ID:                  uuid.MustParse(guardrail.MetricID.String()),
			Name:                guardrail.Name,
			Type:                entities.MetricType(guardrail.Type),
			NumeratorEvent:      guardrail.NumeratorEvent.String,
			DenominatorEvent:    guardrail.DenominatorEvent.String,
			ValueProperty:       guardrail.ValueProperty.String,
			RequiresAttribution: guardrail.RequiresAttribution.Bool,
			ExperimentID:        uuid.MustParse(guardrail.ExperimentID.String()),
		},
		CreatedAt: guardrail.CreatedAt.Time,
		UpdatedAt: guardrail.UpdatedAt.Time,
	}, nil
}

func (r *GuardrailRepository) GetByExperiment(ctx context.Context, experimentID uuid.UUID, enabled *bool) ([]*entities.Guardrail, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	guardrails, err := r.queries.GetGuardrailByExperiment(ctx, queries.GetGuardrailByExperimentParams{
		ExperimentID: UUIDToPgtypeUUID(experimentID),
		Enabled:      BoolToPgtypeBool(enabled),
	})
	if err != nil {
		log.Errorf("Error getting guardrails: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Guardrail{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}

	var guardrailsRes []*entities.Guardrail

	for _, guardrail := range guardrails {
		g := &entities.Guardrail{
			ID:            uuid.MustParse(guardrail.ID.String()),
			ExperimentID:  uuid.MustParse(guardrail.ExperimentID.String()),
			MetricID:      uuid.MustParse(guardrail.MetricID.String()),
			Threshold:     NumericToFloat(guardrail.Threshold),
			UserID:        uuid.MustParse(guardrail.UserID.String()),
			WindowSeconds: int(guardrail.WindowSeconds),
			Action:        entities.GuardrailAction(guardrail.Action),
			Enabled:       guardrail.Enabled,
			Direction:     entities.GuardrailDirection(guardrail.Direction),
			Metric: &entities.Metric{
				ID:                  uuid.MustParse(guardrail.MetricID.String()),
				Name:                guardrail.Name,
				Type:                entities.MetricType(guardrail.Type),
				NumeratorEvent:      guardrail.NumeratorEvent.String,
				DenominatorEvent:    guardrail.DenominatorEvent.String,
				ValueProperty:       guardrail.ValueProperty.String,
				RequiresAttribution: guardrail.RequiresAttribution.Bool,
				ExperimentID:        uuid.MustParse(guardrail.ExperimentID.String()),
			},
			CreatedAt: guardrail.CreatedAt.Time,
			UpdatedAt: guardrail.UpdatedAt.Time,
		}
		guardrailsRes = append(guardrailsRes, g)
	}

	return guardrailsRes, nil
}

func (r *GuardrailRepository) Update(ctx context.Context, guardrail *entities.Guardrail) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	_, err := r.queries.UpdateGuardrail(ctx, queries.UpdateGuardrailParams{
		ID:            UUIDToPgtypeUUID(guardrail.ID),
		ExperimentID:  UUIDToPgtypeUUID(guardrail.ExperimentID),
		MetricID:      UUIDToPgtypeUUID(guardrail.MetricID),
		Enabled:       guardrail.Enabled,
		Threshold:     FloatToNumeric(guardrail.Threshold),
		Direction:     string(guardrail.Direction),
		WindowSeconds: int32(guardrail.WindowSeconds),
		Action:        string(guardrail.Action),
		UpdatedAt:     TimeToPgtypeTimestampz(guardrail.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error updating guardrail: %s", err)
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

func (r *GuardrailRepository) Delete(ctx context.Context, id, experimentID uuid.UUID) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	err := r.queries.DeleteGuardrail(ctx, queries.DeleteGuardrailParams{
		ID:           UUIDToPgtypeUUID(id),
		ExperimentID: UUIDToPgtypeUUID(experimentID),
	})
	if err != nil {
		log.Errorf("Error deleting guardrail: %s", err)
		return &entities.DomainError{
			Message: "failed to delete guardrail",
			Err:     err,
		}
	}
	return nil
}

func (r *GuardrailRepository) RecordIncident(ctx context.Context, incident *entities.GuardrailIncident) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	_, err := r.queries.CreateIncident(ctx, queries.CreateIncidentParams{
		ID:            UUIDToPgtypeUUID(incident.ID),
		MetricID:      UUIDToPgtypeUUID(incident.MetricID),
		ExperimentID:  UUIDToPgtypeUUID(incident.ExperimentID),
		GuardrailID:   UUIDToPgtypeUUID(incident.GuardrailID),
		Direction:     string(incident.Direction),
		TriggeredAt:   TimeToPgtypeTimestampz(incident.TriggeredAt),
		MetricValue:   FloatToNumeric(incident.MetricValue),
		Threshold:     FloatToNumeric(incident.Threshold),
		Action:        string(incident.Action),
		WindowSeconds: int32(incident.WindowSeconds),
		VariantName:   StringToText(incident.VariantName),
	})
	if err != nil {
		log.Errorf("Error creating incident: %s", err)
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

func (r *GuardrailRepository) GetIncidents(ctx context.Context, expID uuid.UUID, filter entities.PaginationFilter) ([]*entities.GuardrailIncident, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	incidents, err := r.queries.GetIncidents(ctx, queries.GetIncidentsParams{
		ExperimentID: UUIDToPgtypeUUID(expID),
		Limit:        int32(filter.Limit),
		Offset:       int32(filter.Offset * filter.Limit),
	})
	if err != nil {
		log.Errorf("Error getting incidents: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.GuardrailIncident{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to create experiment",
			Err:     err,
		}
	}

	var incidentsRes []*entities.GuardrailIncident

	for _, incident := range incidents {
		i := &entities.GuardrailIncident{
			ID:            uuid.MustParse(incident.ID.String()),
			ExperimentID:  uuid.MustParse(incident.ExperimentID.String()),
			MetricID:      uuid.MustParse(incident.MetricID.String()),
			GuardrailID:   uuid.MustParse(incident.GuardrailID.String()),
			TriggeredAt:   incident.TriggeredAt.Time,
			Direction:     entities.GuardrailDirection(incident.Direction),
			MetricValue:   NumericToFloat(incident.MetricValue),
			Threshold:     NumericToFloat(incident.Threshold),
			Action:        entities.GuardrailAction(incident.Action),
			WindowSeconds: int(incident.WindowSeconds),
			VariantName:   incident.VariantName.String,
		}

		incidentsRes = append(incidentsRes, i)
	}

	return incidentsRes, nil
}

func (r *GuardrailRepository) GetIncidentsTotal(ctx context.Context, expID uuid.UUID) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	total, err := r.queries.GetIncidentsTotal(ctx, UUIDToPgtypeUUID(expID))
	if err != nil {
		log.Errorf("Error getting incidents total: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "failed to get incidents total",
			Err:     err,
		}
	}
	return total, nil
}
