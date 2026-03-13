package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
)

type AttributionRepository struct {
	client redis.UniversalClient
	logger *logger.Logger
}

func NewAttributionRepository(client redis.UniversalClient, logger *logger.Logger) *AttributionRepository {
	return &AttributionRepository{
		client: client,
		logger: logger,
	}
}

func (r *AttributionRepository) StorePendingEvent(ctx context.Context, event *entities.Event) error {
	key := fmt.Sprintf("pending:%s", event.DecideID)

	eventJSON, err := json.Marshal(event)
	if err != nil {
		r.logger.Errorf("Error marshalling event: %s", err)
		return err
	}

	err = r.client.LPush(ctx, key, eventJSON).Err()
	if err != nil {
		r.logger.Errorf("Error pushing event to redis: %s", err)
		return err
	}

	return r.client.Expire(ctx, key, 7*24*time.Hour).Err()
}

func (r *AttributionRepository) GetPendingEvents(ctx context.Context, decideID string) ([]*entities.Event, error) {
	key := fmt.Sprintf("pending:%s", decideID)

	values, err := r.client.LRange(ctx, key, 0, -1).Result()
	if errors.Is(err, redis.Nil) {
		r.logger.Infof("No pending events found for decide: %s", decideID)
		return []*entities.Event{}, nil
	}
	if err != nil {
		r.logger.Errorf("Error fetching pending events: %s", err)
		return nil, err
	}

	events := make([]*entities.Event, 0, len(values))
	for _, val := range values {
		var event entities.Event
		if err := json.Unmarshal([]byte(val), &event); err != nil {
			r.logger.Errorf("Error unmarshalling event: %s", err)
			continue
		}
		events = append(events, &event)
	}

	return events, nil
}

func (r *AttributionRepository) DeletePendingEvents(ctx context.Context, decideID string) error {
	key := fmt.Sprintf("pending:%s", decideID)
	return r.client.Del(ctx, key).Err()
}

func (r *AttributionRepository) HasExposure(ctx context.Context, decideID string) (bool, error) {
	key := fmt.Sprintf("exposure:%s", decideID)

	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		r.logger.Errorf("Error checking if exposure exists: %s", err)
		return false, err
	}

	return exists > 0, nil
}

func (r *AttributionRepository) SetExposure(ctx context.Context, decideID string, ttl time.Duration) error {
	key := fmt.Sprintf("exposure:%s", decideID)
	return r.client.Set(ctx, key, "1", ttl).Err()
}
