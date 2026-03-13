package main

import (
	"log"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"go_src/app"
	"go_src/internal/infra/config"
	"go_src/internal/infra/logger"
)

// @title           Backend API
// @version         1.0
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description "Type 'Bearer TOKEN' to correctly set the API Key"

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	logger, err := logger.NewLogger(cfg)
	if err != nil {
		log.Fatal(err)
	}

	logger.Infof("config loaded, debug: %v", cfg.Debug)

	fx.New(
		fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
			defer func(Zap *zap.Logger) {
				err := Zap.Sync()
				if err != nil {
					println(err)
				}
			}(logger.Zap)

			return &fxevent.ZapLogger{Logger: logger.Zap}
		}),
		fx.Supply(logger.Zap, logger, cfg),
		app.ControlApp,
	).Run()
}
