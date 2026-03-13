package redis

import (
	"context"
	"time"

	"github.com/go-redis/cache/v9"
	"go.uber.org/fx"

	"go_src/internal/domain/entities"
	"go_src/internal/domain/repositories"
	"go_src/internal/infra/config"
	"go_src/internal/infra/health"
	"go_src/internal/infra/logger"
)

type Cache struct {
	cache                *cache.Cache
	logger               *logger.Logger
	experimentRepository repositories.ExperimentRepository
	featureRepository    repositories.FeatureRepository
	eventRepository      repositories.EventRepository
	health               *health.Checker
}

func New(rdb *cache.Cache, config *config.Config, health *health.Checker, eventRepository repositories.EventRepository, experimentRepository repositories.ExperimentRepository, featureRepository repositories.FeatureRepository, logger *logger.Logger, lc fx.Lifecycle) *Cache {
	cache := &Cache{
		cache:                rdb,
		experimentRepository: experimentRepository,
		eventRepository:      eventRepository,
		featureRepository:    featureRepository,
		logger:               logger,
		health:               health,
	}
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if config.IsControl {

				err := cache.Refresh(ctx)
				if err == nil {
					health.MarkCacheAsWarmed()
				} else {
					logger.Errorf("redis refresh failed: %v", err)
				}
				go cache.StartPoller(ctxWithCancel)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			return nil
		},
	})
	return cache
}

func (r *Cache) GetEventType(ctx context.Context, eventKey string) (*entities.Event, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	var eventType *entities.Event
	key := "config:event:" + eventKey
	err := r.cache.Once(&cache.Item{
		Ctx:   ctx,
		Key:   key,
		Value: &eventType,
		TTL:   time.Minute,
		Do:    func(*cache.Item) (interface{}, error) { return r.eventRepository.GetEventTypeByKey(ctx, eventKey) },
	})
	if err != nil {
		log.Errorf("redis get event type failed: %v", err)
		return nil, err
	}
	return eventType, nil
}

func (r *Cache) GetActiveExperiment(ctx context.Context, flagKey string) (*entities.Experiment, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	var experiment *entities.Experiment
	key := "config:exp:" + flagKey
	err := r.cache.Once(&cache.Item{
		Ctx:   ctx,
		Key:   key,
		Value: &experiment,
		TTL:   time.Minute,
		Do: func(*cache.Item) (interface{}, error) {
			return r.experimentRepository.GetActiveByKey(ctx, flagKey)
		},
	})
	if err != nil {
		log.Errorf("redis get experiment failed: %v", err)
		return nil, err
	}
	return experiment, nil
}

func (r *Cache) GetFeature(ctx context.Context, flag string) (*entities.Feature, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	var feature *entities.Feature
	key := "config:feature:" + flag
	err := r.cache.Once(&cache.Item{
		Ctx:   ctx,
		Key:   key,
		Value: &feature,
		TTL:   time.Minute,
		Do: func(*cache.Item) (interface{}, error) {
			return r.featureRepository.GetByKey(ctx, flag)
		},
	})
	if err != nil {
		log.Errorf("redis get feature failed: %v", err)
		return nil, err
	}
	return feature, nil
}

func (c *Cache) StartPoller(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				err := c.Refresh(ctx)
				if err != nil {
					c.logger.Error(err)
				}
			}
		}
	}()
}

func (c *Cache) Refresh(ctx context.Context) error {
	experiments, err := c.experimentRepository.GetActiveExperiments(ctx)
	if err != nil {
		c.logger.Errorf("failed to refresh experiments: %s", err.Error())
		return err
	}
	for _, experiment := range experiments {
		err = c.cache.Set(&cache.Item{
			Ctx:   ctx,
			Key:   "config:exp:" + experiment.FlagKey,
			Value: &experiment,
			TTL:   time.Minute * 10,
		})
		if err != nil {
			c.logger.Errorf("failed to save refreshed experiments: %s", err.Error())
			return err
		}
	}

	features, err := c.featureRepository.GetAllFeatures(ctx)
	if err != nil {
		c.logger.Errorf("failed to refresh features: %s", err.Error())
		return err
	}
	for _, feature := range features {
		err = c.cache.Set(&cache.Item{
			Ctx:   ctx,
			Key:   "config:feature:" + feature.Key,
			Value: &feature,
			TTL:   time.Minute * 10,
		})
		if err != nil {
			c.logger.Errorf("failed to save refreshed features: %s", err.Error())
			return err
		}
	}
	isArchived := false
	eventTypes, err := c.eventRepository.GetListEventType(ctx, &isArchived)
	if err != nil {
		c.logger.Errorf("failed to refresh event types: %s", err.Error())
		return err
	}
	for _, eventType := range eventTypes {
		err = c.cache.Set(&cache.Item{
			Ctx:   ctx,
			Key:   "config:event:" + eventType.Key,
			Value: &eventType,
			TTL:   time.Minute * 10,
		})
		if err != nil {
			c.logger.Errorf("failed to save refreshed features: %s", err.Error())
			return err
		}
	}
	return nil
}
