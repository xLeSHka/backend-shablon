package common

import (
	"time"

	"github.com/google/uuid"

	"go_src/internal/domain/entities"
)

type UserResult struct {
	ID              uuid.UUID
	Email           string
	NormalizedEmail string
	FullName        string
	PasswordHash    string
	Role            entities.UserRole
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
