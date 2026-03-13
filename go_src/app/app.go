package app

import (
	"go.uber.org/fx"

	"go_src/internal/application/interfaces"
	"go_src/internal/application/services"
	"go_src/internal/domain/repositories"
	"go_src/internal/infra/postgres"
	"go_src/internal/infra/server"
	"go_src/internal/infra/validate"
	"go_src/internal/transport/api/handlers/auth"
	"go_src/internal/transport/api/handlers/user"
	"go_src/internal/transport/api/middlewares"
)

var ControlRepositories = fx.Module("repositories",
	fx.Provide(
		fx.Annotate(
			postgres.NewUserRepository,
			fx.As(new(repositories.UserRepository)),
		),
	),
)

var ControlServices = fx.Module("services",
	fx.Provide(
		fx.Annotate(
			services.NewUserService,
			fx.As(new(interfaces.UserService)),
		),

		fx.Annotate(
			services.NewAuthService,
			fx.As(new(interfaces.AuthService)),
		),
	),
)

var ControlTransport = fx.Module("transport",
	fx.Invoke(
		auth.NewRouter,
		user.NewRouter,
	),
)

var ControlApp = fx.Options(
	fx.Provide(

		validate.NewValidate,
		validate.NewConform,
		server.NewEcho,
		middlewares.NewLogger,
		postgres.NewPostgresConnection,
	),
	ControlRepositories,
	ControlServices,
	ControlTransport,
)
