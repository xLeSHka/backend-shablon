package server

import (
	"context"
	"errors"
	"fmt"
	"go_src/internal/infra/config"
	"go_src/internal/infra/logger"
	"net/http"

	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/bytedance/sonic"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/fx"
)

func getSpec() (string, error) {
	return scalar.ApiReferenceHTML(&scalar.Options{
		SpecURL: "./gp_src/docs/swagger.json",
		CustomOptions: scalar.CustomOptions{
			PageTitle: "GO Backend API",
		},
		DarkMode: true,
	})
}

type sonicJSONSerializer struct{}

func (s *sonicJSONSerializer) Serialize(c echo.Context, i interface{}, indent string) error {
	enc := sonic.ConfigStd.NewEncoder(c.Response())
	if indent != "" {
		enc.SetIndent("", indent)
	}
	return enc.Encode(i)
}

func (s *sonicJSONSerializer) Deserialize(c echo.Context, i interface{}) error {
	return sonic.ConfigStd.NewDecoder(c.Request().Body).Decode(i)
}

func NewEcho(
	lc fx.Lifecycle,
	cfg *config.Config,
	logger *logger.Logger,
	loggerWare echo.MiddlewareFunc,
) (*echo.Echo, error) {
	var swaggerContent string
	var err error
	if !cfg.IsTest {
		swaggerContent, err = getSpec()
		if err != nil {
			return nil, err
		}
	}
	router := echo.New()

	if !cfg.Debug {
		router.Use(middleware.Recover())
	}

	router.JSONSerializer = &sonicJSONSerializer{}

	router.HideBanner = true

	router.HidePort = true
	router.Use(middleware.RequestID())
	router.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowCredentials: true,
		AllowHeaders:     []string{"Origin", "X-Requested-With", "Content-Type", "Accept", "Authorization"},
		AllowMethods:     []string{"POST", "OPTIONS", "GET", "PUT", "DELETE", "PATCH"},
	}))

	router.Use(loggerWare)
	router.GET("/api/v1/health", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })

	if !cfg.IsTest {
		router.GET("/api/v1/docs", func(c echo.Context) error { return c.HTML(200, swaggerContent) })
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Infof("starting server on :%d", cfg.ServerPort)
			go func() {
				err := router.Start(fmt.Sprintf(":%d", cfg.ServerPort))
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Fatalf("failed to stop server gracefully: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Infof("stopping server on :%d", cfg.ServerPort)
			return router.Shutdown(ctx)
		},
	})
	return router, nil
}
