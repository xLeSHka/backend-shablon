package common

import (
	"time"

	"github.com/google/uuid"
)

type UserResult struct {
	ID              uuid.UUID
	Email           string
	NormalizedEmail string
	FullName        string
	PasswordHash    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
