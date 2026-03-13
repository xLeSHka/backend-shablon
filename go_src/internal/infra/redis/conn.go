package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/cache/v9"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"

	"go_src/internal/infra/config"
	"go_src/internal/infra/logger"
)

func NewRDB(config *config.Config, logger *logger.Logger, lc fx.Lifecycle) (*cache.Cache, redis.UniversalClient, error) {
	universal := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:          config.ClusterAddrs,
		PoolSize:       config.PoolSize,
		MinIdleConns:   config.MinIdleConns,
		DialTimeout:    config.DialTimeout,
		ReadTimeout:    config.ReadTimeout,
		WriteTimeout:   config.WriteTimeout,
		ReadOnly:       true,
		RouteByLatency: true,
	})
	mycache := cache.New(&cache.Options{
		Redis:      universal,
		LocalCache: cache.NewTinyLFU(10000, 3*time.Minute),
	})

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			if err := universal.Ping(pingCtx).Err(); err != nil {
				return fmt.Errorf("redis ping failed: %w", err)
			}
			return nil
		},
		OnStop: func(c context.Context) error {
			return universal.Close()
		},
	})
	return mycache, universal, nil
}
