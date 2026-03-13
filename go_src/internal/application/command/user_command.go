package command

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/common"
)

type UpdateUserCommand struct {
	Ctx      context.Context
	ID       uuid.UUID
	Email    string
	Password string
	FullName string
}
type UpdateUserCommandResult struct {
	Result *common.UserResult
}
type UpdateUserRoleCommand struct {
	Ctx context.Context
	ID  uuid.UUID
}
