package repositories

import (
	"context"
	"time"

	"go_src/internal/domain/entities"
)

type CacheRepository interface {
	GetActiveExperiment(ctx context.Context, flagKey string) (*entities.Experiment, error)
	GetFeature(ctx context.Context, flag string) (*entities.Feature, error)
	GetEventType(ctx context.Context, key string) (*entities.Event, error)
}
type DeduplicateRepository interface {
	Deduplicate(ctx context.Context, events []*entities.Event) (map[string]bool, error)
}
type AttributionRepository interface {
	StorePendingEvent(ctx context.Context, event *entities.Event) error
	GetPendingEvents(ctx context.Context, decideID string) ([]*entities.Event, error)
	HasExposure(ctx context.Context, decideID string) (bool, error)
	SetExposure(ctx context.Context, decideID string, ttl time.Duration) error
	DeletePendingEvents(ctx context.Context, decideID string) error
}
