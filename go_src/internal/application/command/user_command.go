package command

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/common"
	"go_src/internal/domain/entities"
)

type CreateUserCommand struct {
	Ctx      context.Context
	Email    string
	Password string
	FullName string
	Role     entities.UserRole
}
type CreateUserCommandResult struct {
	Result *common.UserResult
}
type UpdateUserCommand struct {
	Ctx      context.Context
	ID       uuid.UUID
	Role     entities.UserRole
	Email    string
	Password string
	FullName string
}
type UpdateUserCommandResult struct {
	Result *common.UserResult
}
type UpdateUserRoleCommand struct {
	Ctx  context.Context
	ID   uuid.UUID
	Role entities.UserRole
}
