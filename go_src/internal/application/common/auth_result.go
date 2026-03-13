package common

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type TokenResult struct {
	Token string
}
type VerifyTokenResult struct {
	UserID uuid.UUID
}

type MiddlewareResult struct {
	Middleware echo.MiddlewareFunc
}
