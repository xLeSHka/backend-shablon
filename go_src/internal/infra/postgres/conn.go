package postgres

import (
	"context"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"go.uber.org/fx"

	prod_26_ind1 "backend"
	"go_src/internal/domain/entities"
	"go_src/internal/infra/config"
	"go_src/internal/infra/logger"
	queries "go_src/internal/infra/postgres/sqlc"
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
			if cfg.IsControl {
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
				passwordHash, err := argon2id.CreateHash(cfg.AdminPassword, argon2id.DefaultParams)
				if err != nil {
					return err
				}
				rq := queries.New(pool)
				adminID := uuid.MustParse("dc4483ee-8fda-45c5-9577-fb1d3aa11336")
				_, err = rq.CreateUser(ctx, queries.CreateUserParams{
					ID:              UUIDToPgtypeUUID(adminID),
					Email:           cfg.AdminEmail,
					NormalizedEmail: entities.NormalizeEmail(cfg.AdminEmail),
					FullName:        cfg.AdminFullname,
					PasswordHash:    passwordHash,
					Role:            "admin",
					CreatedAt:       TimeToPgtypeTimestampz(time.Now()),
					UpdatedAt:       TimeToPgtypeTimestampz(time.Now()),
				})
				if err != nil {
					l.Warnf("unable to create admin user: %s", err)
				}
				_, err = rq.CreateEventType(ctx, queries.CreateEventTypeParams{
					Key:                "exposure",
					Name:               "Просмотр варианта",
					RequiredProperties: []byte(`["element"]`),
					ValidationRule:     []byte(`{"element":"string"}`),
					RequiresExposure:   pgtype.Bool{Valid: true, Bool: false},
					IsArchived:         pgtype.Bool{Valid: true, Bool: false},
					CreatedAt:          TimeToPgtypeTimestampz(time.Now()),
					UpdatedAt:          TimeToPgtypeTimestampz(time.Now()),
				})
				if err != nil {
					l.Warnf("unable to create exposure event type: %s", err)
				}
				_, err = rq.CreateEventType(ctx, queries.CreateEventTypeParams{
					Key:                "click",
					Name:               "Клик по кнопке",
					RequiredProperties: []byte(`["element"]`),
					ValidationRule:     []byte(`{"element":"string"}`),
					RequiresExposure:   pgtype.Bool{Valid: true, Bool: true},
					IsArchived:         pgtype.Bool{Valid: true, Bool: false},
					CreatedAt:          TimeToPgtypeTimestampz(time.Now()),
					UpdatedAt:          TimeToPgtypeTimestampz(time.Now()),
				})
				if err != nil {
					l.Warnf("unable to create exposure event type: %s", err)
				}
				_, err = rq.CreateEventType(ctx, queries.CreateEventTypeParams{
					Key:                "purchase",
					Name:               "Покупка",
					RequiredProperties: []byte(`["revenue","load_time"]`),
					ValidationRule:     []byte(`{"revenue":"number","load_time":"number"}`),
					RequiresExposure:   pgtype.Bool{Valid: true, Bool: true},
					IsArchived:         pgtype.Bool{Valid: true, Bool: false},
					CreatedAt:          TimeToPgtypeTimestampz(time.Now()),
					UpdatedAt:          TimeToPgtypeTimestampz(time.Now()),
				})
				if err != nil {
					l.Warnf("unable to create exposure event type: %s", err)
				}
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
