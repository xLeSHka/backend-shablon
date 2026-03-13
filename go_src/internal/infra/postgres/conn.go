package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"go.uber.org/fx"

	prod_26_ind1 "go_src"
	"go_src/internal/infra/config"
	"go_src/internal/infra/logger"
)

func NewPostgresConnection(
	lc fx.Lifecycle,
	l *logger.Logger,
	cfg *config.Config,
) (*pgxpool.Pool, error) {
	pgxCfg, err := pgxpool.ParseConfig(cfg.DbUrl)
	if err != nil {
		return nil, err
	}
	pgxCfg.MaxConns = 10
	pgxCfg.MinConns = 2
	pgxCfg.MaxConnLifetime = time.Hour
	pgxCfg.MaxConnIdleTime = time.Minute * 30
	pgxCfg.HealthCheckPeriod = time.Minute
	if cfg.Debug {
		pgxCfg.ConnConfig.Tracer = &logger.PgxAdapter{Log: l.SugaredLogger}
	}
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	pool, err := pgxpool.NewWithConfig(ctxWithCancel, pgxCfg)
	if err != nil {
		cancel()
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := pool.Ping(ctx); err != nil {
				return err
			}
			goose.SetBaseFS(prod_26_ind1.PostgresMigrations)
			goose.SetLogger(&logger.ZapGooseAdapter{Zap: l.Zap})

			if err := goose.SetDialect("postgres"); err != nil {
				return err
			}

			db := stdlib.OpenDBFromPool(pool)

			if err := goose.Up(db, "sql/migrations/postgres"); err != nil {
				return err
			}

			if err := db.Close(); err != nil {
				return err
			}
			l.Info("migrations applied")

			if err != nil {
				l.Warnf("unable to create exposure event type: %s", err)
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			pool.Close()
			cancel()
			l.Info("db connection closed")
			return nil
		},
	})
	return pool, nil
}
