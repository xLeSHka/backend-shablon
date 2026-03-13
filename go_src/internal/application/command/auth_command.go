package command

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/common"
	"go_src/internal/domain/entities"
)

type LoginCommand struct {
	Ctx      context.Context
	Email    string
	Password string
}
type LoginCommandResult struct {
	Result *common.TokenResult
}
type VerifyTokenCommand struct {
	Ctx        context.Context
	AuthHeader string
}
type VerifyTokenCommandResult struct {
	Result *common.VerifyTokenResult
}
type VerifyPasswordCommand struct {
	Ctx          context.Context
	PasswordHash string
	Password     string
}
type GenerateTokenCommand struct {
	Ctx    context.Context
	UserID uuid.UUID
	Role   entities.UserRole
}
type GenerateTokenCommandResult struct {
	Result *common.TokenResult
}
