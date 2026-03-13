package auth

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"go_src/internal/application/interfaces"
	"go_src/internal/infra/logger"
)

type Route struct {
	authService interfaces.AuthService
	validator   *validator.Validate
	logger      *logger.Logger
	userService interfaces.UserService
	conform     *mold.Transformer
}
type FxOpts struct {
	fx.In
	AuthService interfaces.AuthService
	Validator   *validator.Validate
	Logger      *logger.Logger
	Router      *echo.Echo
	UserService interfaces.UserService
	Conform     *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		authService: opts.AuthService,
		validator:   opts.Validator,
		logger:      opts.Logger,
		userService: opts.UserService,
		conform:     opts.Conform,
	}
	authGroup := opts.Router.Group("/api/v1/auth")

	authGroup.POST("/login", router.login)
	authGroup.POST("/register", router.register)
	return router
}
