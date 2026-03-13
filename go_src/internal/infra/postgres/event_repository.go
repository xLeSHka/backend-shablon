package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type EventRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewEventRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *EventRepository {
	return &EventRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *EventRepository) CreateEventType(ctx context.Context, event *entities.Event) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	requiredProps, err := json.Marshal(event.RequiredProperties)
	if err != nil {
		log.Errorf("failed to marshal required properties: %v", err)
		return &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}

	validationRules, err := json.Marshal(event.ValidationRules)
	if err != nil {
		log.Errorf("failed to marshal validation rules: %v", err)
		return &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}
	_, err = r.queries.CreateEventType(ctx, queries.CreateEventTypeParams{
		Key:                event.Key,
		Name:               event.Name,
		Description:        StringToText(event.Description),
		RequiresExposure:   BoolToPgtypeBool(&event.RequiresExposure),
		RequiredProperties: requiredProps,
		ValidationRule:     validationRules,
		IsArchived:         BoolToPgtypeBool(&event.IsArchived),
		CreatedAt:          TimeToPgtypeTimestampz(event.CreatedAt),
		UpdatedAt:          TimeToPgtypeTimestampz(event.UpdatedAt),
	})
	if err != nil {
		log.Errorf("failed to create event: %v", err)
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

func (r *EventRepository) GetEventTypeByKey(ctx context.Context, key string) (*entities.Event, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	event, err := r.queries.GetEventTypeByKey(ctx, key)
	if err != nil {
		log.Errorf("failed to get event by key: %v", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "event not found",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}

	return fromSqlcEvent(event)
}

func fromSqlcEvent(event queries.EventType) (*entities.Event, error) {
	ev := &entities.Event{
		Key:              event.Key,
		Name:             event.Name,
		Description:      event.Description.String,
		RequiresExposure: event.RequiresExposure.Bool,
		IsArchived:       event.IsArchived.Bool,
		CreatedAt:        event.CreatedAt.Time,
		UpdatedAt:        event.UpdatedAt.Time,
	}
	if len(event.RequiredProperties) == 0 {
		ev.RequiredProperties = []string{}
	} else {
		if err := json.Unmarshal(event.RequiredProperties, &ev.RequiredProperties); err != nil {
			return nil, &entities.DomainError{
				Message: "failed to parse required properties",
				Err:     err,
			}
		}
	}
	if len(event.ValidationRules) == 0 {
		ev.ValidationRules = map[string]string{}
	} else {
		if err := json.Unmarshal(event.ValidationRules, &ev.ValidationRules); err != nil {
			return nil, &entities.DomainError{
				Message: "failed to parse validation rules",
				Err:     err,
			}
		}
	}
	return ev, nil
}

func (r *EventRepository) GetListEventType(ctx context.Context, isArchived *bool) ([]*entities.Event, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	events, err := r.queries.GetAllEventType(ctx, BoolToPgtypeBool(isArchived))
	if err != nil {
		log.Errorf("failed to get events: %v", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Event{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get experiments",
			Err:     err,
		}
	}
	results := make([]*entities.Event, 0, len(events))
	for _, event := range events {
		ev, err := fromSqlcEvent(event)
		if err != nil {
			log.Errorf("failed to get event: %v", err)
			return nil, err
		}
		results = append(results, ev)
	}
	return results, nil
}

func (r *EventRepository) UpdateEventType(ctx context.Context, event *entities.Event) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	requiredProps, err := json.Marshal(event.RequiredProperties)
	if err != nil {
		log.Errorf("failed to marshal required properties: %v", err)
		return &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}

	validationRules, err := json.Marshal(event.ValidationRules)
	if err != nil {
		log.Errorf("failed to marshal validation rules: %v", err)
		return &entities.DomainError{
			Message: err.Error(),
			Err:     err,
		}
	}

	_, err = r.queries.UpdateEventType(ctx, queries.UpdateEventTypeParams{
		Key:                event.Key,
		Name:               event.Name,
		Description:        StringToText(event.Description),
		RequiresExposure:   BoolToPgtypeBool(&event.RequiresExposure),
		RequiredProperties: requiredProps,
		ValidationRules:    validationRules,
		UpdatedAt:          TimeToPgtypeTimestampz(event.UpdatedAt),
	})
	if err != nil {
		log.Errorf("failed to update event: %v", err)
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
				Message: "event not found",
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

func (r *EventRepository) DeleteEventType(ctx context.Context, key string, updatedAt time.Time) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	_, err := r.queries.ArchiveEventType(ctx, queries.ArchiveEventTypeParams{
		Key:       key,
		UpdatedAt: TimeToPgtypeTimestampz(updatedAt),
	})
	if err != nil {
		log.Errorf("failed to delete event: %v", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return &entities.DomainError{
				Message: "event not found",
				Err:     entities.ErrNotFound,
			}
		}
		return &entities.DomainError{
			Message: "failed to delete event",
			Err:     err,
		}
	}
	return nil
}
