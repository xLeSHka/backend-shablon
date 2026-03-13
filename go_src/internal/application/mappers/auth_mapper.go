package mappers

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"go_src/internal/application/common"
	"go_src/internal/domain/entities"
)

func NewTokenResultFromEntity(entity string) *common.TokenResult {
	return &common.TokenResult{
		Token: entity,
	}
}

func NewVerifyTokenResultFromEntity(userId uuid.UUID, role entities.UserRole) *common.VerifyTokenResult {
	return &common.VerifyTokenResult{
		UserID: userId,
		Role:   role,
	}
}

func NewMiddlewareResultFromEntity(entity echo.MiddlewareFunc) *common.MiddlewareResult {
	return &common.MiddlewareResult{
		Middleware: entity,
	}
}
