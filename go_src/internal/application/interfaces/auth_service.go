package interfaces

import (
	"github.com/labstack/echo/v4"

	"go_src/internal/application/command"
)

type AuthService interface {
	Register(userCommand *command.RegisterCommand) (*command.RegisterCommandResult, error)
	Login(loginCommand *command.LoginCommand) (result *command.LoginCommandResult, err error)
	VerifyToken(verifyTokenCommand *command.VerifyTokenCommand) (*command.VerifyTokenCommandResult, error)
	VerifyPassword(verifyPassword *command.VerifyPasswordCommand) error
	GenerateToken(generateTokenCommand *command.GenerateTokenCommand) (*command.GenerateTokenCommandResult, error)
	GetMiddleware() echo.MiddlewareFunc
}
