package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
)

type FeatureRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewFeatureRepository(pgxpool *pgxpool.Pool, logger *logger.Logger) *FeatureRepository {
	return &FeatureRepository{
		pgxpool: pgxpool,
		logger:  logger,
		queries: queries.New(pgxpool),
	}
}

func (r *FeatureRepository) Create(ctx context.Context, feature *entities.Feature) (*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	defaultValueJSON, err := json.Marshal(feature.DefaultValue)
	if err != nil {
		log.Errorf("Error marshalling default value: %s", err)
		return nil, &entities.DomainError{
			Message: "failed to marshal default value",
			Err:     entities.ErrInvalidInput,
		}
	}
	createdFeature, err := r.queries.CreateFeature(ctx, queries.CreateFeatureParams{
		ID:           UUIDToPgtypeUUID(feature.ID),
		Key:          feature.Key,
		Description:  StringToText(feature.Description),
		ValueType:    string(feature.ValueType),
		DefaultValue: defaultValueJSON,
		CreatedAt:    TimeToPgtypeTimestampz(feature.CreatedAt),
		UpdatedAt:    TimeToPgtypeTimestampz(feature.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error creating feature: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23502" {
				return nil, &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23503" {
				return nil, &entities.DomainError{
					Message: "required record not exists",
					Err:     entities.ErrNotFound,
				}
			}
			if pgErr.Code == "23505" {
				return nil, &entities.DomainError{
					Message: "duplicate key value violates unique constraint",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create feature",
			Err:     err,
		}
	}
	return fromSqlcFeature(createdFeature)
}

func (r *FeatureRepository) Update(ctx context.Context, feature *entities.Feature) (*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	defaultValueJSON, err := json.Marshal(feature.DefaultValue)
	if err != nil {
		log.Errorf("Error marshalling default value: %s", err)
		return nil, &entities.DomainError{
			Message: "failed to marshal default value",
			Err:     entities.ErrInvalidInput,
		}
	}
	updatedFeature, err := r.queries.UpdateFeature(ctx, queries.UpdateFeatureParams{
		ID:           UUIDToPgtypeUUID(feature.ID),
		DefaultValue: defaultValueJSON,
		UpdatedAt:    TimeToPgtypeTimestampz(feature.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error updating feature: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "feature does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create feature",
			Err:     err,
		}
	}
	return fromSqlcFeature(updatedFeature)
}

func (r *FeatureRepository) GetByKey(ctx context.Context, key string) (*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	feature, err := r.queries.GetFeatureByKey(ctx, key)
	if err != nil {
		log.Errorf("Error getting feature by key: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "feature does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create feature",
			Err:     err,
		}
	}
	return fromSqlcFeature(feature)
}

func (r *FeatureRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	feature, err := r.queries.GetFeatureByID(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting feature by ID: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "feature does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create feature",
			Err:     err,
		}
	}
	return fromSqlcFeature(feature)
}

func (r *FeatureRepository) GetAll(ctx context.Context, filter entities.PaginationFilter) ([]*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	features, err := r.queries.GetAllFeature(ctx, queries.GetAllFeatureParams{
		Limit:  int32(filter.Limit),
		Offset: int32(filter.Limit * filter.Offset),
	})
	if err != nil {
		log.Errorf("Error getting features: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Feature{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get features",
			Err:     err,
		}
	}
	results := make([]*entities.Feature, 0, len(features))
	for _, feature := range features {
		val, err := fromSqlcFeature(feature)
		if err != nil {
			log.Errorf("Error getting features: %s", err)
			return nil, err
		}
		results = append(results, val)
	}
	return results, nil
}

func (r *FeatureRepository) GetAllFeatures(ctx context.Context) ([]*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	features, err := r.queries.GetAllFeatures(ctx)
	if err != nil {
		log.Errorf("Error getting features: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.Feature{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get features",
			Err:     err,
		}
	}
	results := make([]*entities.Feature, 0, len(features))
	for _, feature := range features {
		val, err := fromSqlcFeature(feature)
		if err != nil {
			log.Errorf("Error getting features: %s", err)
			return nil, err
		}
		results = append(results, val)
	}
	return results, nil
}

func (r *FeatureRepository) GetTotal(ctx context.Context) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	total, err := r.queries.GetTotalFeatures(ctx)
	if err != nil {
		log.Errorf("Error getting total features: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "failed to get total features",
			Err:     err,
		}
	}
	return total, nil
}

func fromSqlcFeature(featureFlag queries.FeatureFlag) (*entities.Feature, error) {
	var value interface{}
	err := json.Unmarshal(featureFlag.DefaultValue, &value)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "failed to unmarshal default value",
			Err:     err,
		}
	}
	feature := &entities.Feature{
		ID:           uuid.MustParse(featureFlag.ID.String()),
		Key:          featureFlag.Key,
		Description:  featureFlag.Description.String,
		ValueType:    entities.ValueType(featureFlag.ValueType),
		DefaultValue: value,
		CreatedAt:    featureFlag.CreatedAt.Time,
		UpdatedAt:    featureFlag.UpdatedAt.Time,
	}
	return feature, nil
}
