package user

import (
	"github.com/go-playground/mold/v4"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"go_src/internal/application/interfaces"
	"go_src/internal/infra/logger"
	"go_src/internal/transport/api/middlewares"
)

type Route struct {
	userService interfaces.UserService
	validator   *validator.Validate
	conform     *mold.Transformer
	logger      *logger.Logger
}
type FxOpts struct {
	fx.In
	UserService interfaces.UserService
	AuthService interfaces.AuthService
	Logger      *logger.Logger
	Validator   *validator.Validate
	Router      *echo.Echo
	Conform     *mold.Transformer
}

func NewRouter(opts FxOpts) *Route {
	router := &Route{
		userService: opts.UserService,
		logger:      opts.Logger,
		validator:   opts.Validator,
		conform:     opts.Conform,
	}
	userGroup := opts.Router.Group("/api/v1/users")

	userGroup.GET("", router.getUsers, middlewares.NewAuth(opts.AuthService))
	userGroup.GET("/me", router.getUser, middlewares.NewAuth(opts.AuthService))
	userGroup.PATCH("/me", router.updateUser, middlewares.NewAuth(opts.AuthService))
	return router
}
