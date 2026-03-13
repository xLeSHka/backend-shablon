package middlewares

import (
	"strings"

	"github.com/labstack/echo/v4"

	"go_src/internal/application/command"
	"go_src/internal/application/interfaces"
	"go_src/internal/infra/logger"
)

func NewAuth(authService interfaces.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			lg := c.Get("logger")
			var log *logger.Logger
			if lg != nil {
				log = lg.(*logger.Logger)
			}
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				log.Error("no authorization header found")
				return echo.ErrUnauthorized
			}
			splitToken := strings.Split(authHeader, "Bearer ")
			if len(splitToken) != 2 {
				log.Error("invalid authorization header")
				return echo.ErrUnauthorized
			}
			verifiedToken, err := authService.VerifyToken(&command.VerifyTokenCommand{
				Ctx:        c.Request().Context(),
				AuthHeader: splitToken[1],
			})
			if err != nil {
				log.Errorf("failed to verify token %s", err)
				return echo.ErrUnauthorized
			}

			c.Set("userID", verifiedToken.Result.UserID.String())
			return next(c)
		}
	}
}
