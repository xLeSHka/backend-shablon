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

type UserRepository struct {
	pgxpool *pgxpool.Pool
	queries *queries.Queries
	logger  *logger.Logger
}

func NewUserRepository(pgxpool *pgxpool.Pool, logger2 *logger.Logger) *UserRepository {
	return &UserRepository{
		pgxpool: pgxpool,
		logger:  logger2,
		queries: queries.New(pgxpool),
	}
}

func (r *UserRepository) Create(ctx context.Context, user *entities.User) (*entities.User, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	createdUser, err := r.queries.CreateUser(ctx, queries.CreateUserParams{
		ID:              UUIDToPgtypeUUID(user.ID),
		Email:           user.Email,
		NormalizedEmail: user.NormalizedEmail,
		FullName:        user.FullName,
		PasswordHash:    user.PasswordHash,
		Role:            string(user.Role),
		CreatedAt:       TimeToPgtypeTimestampz(user.CreatedAt),
		UpdatedAt:       TimeToPgtypeTimestampz(user.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error creating user: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, &entities.DomainError{
					Message: "user already exists",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create user",
			Err:     err,
		}
	}
	return fromSqlcUser(createdUser), nil
}

func (r *UserRepository) Update(ctx context.Context, user *entities.User) (*entities.User, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	updatedUser, err := r.queries.UpdateUser(ctx, queries.UpdateUserParams{
		ID:              UUIDToPgtypeUUID(user.ID),
		Email:           user.Email,
		NormalizedEmail: user.NormalizedEmail,
		FullName:        user.FullName,
		PasswordHash:    user.PasswordHash,
		Role:            string(user.Role),
		UpdatedAt:       TimeToPgtypeTimestampz(user.UpdatedAt),
	})
	if err != nil {
		log.Errorf("Error updating user: %s", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, &entities.DomainError{
					Message: "user already exists",
					Err:     entities.ErrAlreadyExists,
				}
			}
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "user does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create user",
			Err:     err,
		}
	}
	return fromSqlcUser(updatedUser), nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, normalizedEmail string) (*entities.User, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	user, err := r.queries.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		log.Errorf("Error getting user by email: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "user does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create user",
			Err:     err,
		}
	}
	return fromSqlcUser(user), nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	user, err := r.queries.GetUserByID(ctx, UUIDToPgtypeUUID(id))
	if err != nil {
		log.Errorf("Error getting user by ID: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &entities.DomainError{
				Message: "user does not exist",
				Err:     entities.ErrNotFound,
			}
		}
		return nil, &entities.DomainError{
			Message: "failed to create user",
			Err:     err,
		}
	}
	return fromSqlcUser(user), nil
}

func (r *UserRepository) GetAll(ctx context.Context, filter entities.PaginationFilter, role string) ([]*entities.User, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	//nolint:gosec
	users, err := r.queries.GetAllUser(ctx, queries.GetAllUserParams{
		Limit:  int32(filter.Limit),
		Offset: int32(filter.Limit * filter.Offset),
		Role:   StringToText(role),
	})
	if err != nil {
		log.Errorf("Error getting users: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return []*entities.User{}, nil
		}
		return nil, &entities.DomainError{
			Message: "failed to get users",
			Err:     err,
		}
	}
	results := make([]*entities.User, 0, len(users))
	for _, user := range users {
		results = append(results, fromSqlcUser(user))
	}
	return results, nil
}

func (r *UserRepository) GetTotal(ctx context.Context, role string) (int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	total, err := r.queries.GetTotalUsers(ctx, StringToText(role))
	if err != nil {
		log.Errorf("Error getting total users: %s", err)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, &entities.DomainError{
			Message: "failed to get total users",
			Err:     err,
		}
	}
	return total, nil
}

func fromSqlcUser(user queries.User) *entities.User {
	us := &entities.User{
		ID:              uuid.MustParse(user.ID.String()),
		Email:           user.Email,
		NormalizedEmail: user.NormalizedEmail,
		FullName:        user.FullName,
		PasswordHash:    user.PasswordHash,
		Role:            entities.UserRole(user.Role),
		CreatedAt:       user.CreatedAt.Time,
		UpdatedAt:       user.UpdatedAt.Time,
	}
	return us
}
