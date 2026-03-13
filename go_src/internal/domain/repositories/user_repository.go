package repositories

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, feature *entities.User) (*entities.User, error)
	Update(ctx context.Context, feature *entities.User) (*entities.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetAll(ctx context.Context, filter entities.PaginationFilter, role string) ([]*entities.User, error)
	GetTotal(ctx context.Context, role string) (int64, error)
	GetByEmail(ctx context.Context, normalizedEmail string) (*entities.User, error)
}
