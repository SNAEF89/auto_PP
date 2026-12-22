package cache

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"auto_PP/inspection-service/internal/models"

	"github.com/redis/go-redis/v9"
)

type VehicleCache interface {
	Get(ctx context.Context, id int64) (models.Vehicle, bool, error)
	Set(ctx context.Context, vehicle models.Vehicle) error
}

type redisCommands interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
}

type RedisVehicleCache struct {
	client redisCommands
	ttl    time.Duration
}

func NewRedisVehicleCache(
	client redisCommands,
	ttl time.Duration,
) *RedisVehicleCache {
	return &RedisVehicleCache{
		client: client,
		ttl:    ttl,
	}
}

func vehicleCacheKey(id int64) string {
	return "vehicle:" + strconv.FormatInt(id, 10)
}

func (c *RedisVehicleCache) Get(
	ctx context.Context,
	id int64,
) (models.Vehicle, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	data, err := c.client.Get(
		ctx,
		vehicleCacheKey(id),
	).Bytes()

	if errors.Is(err, redis.Nil) {
		return models.Vehicle{}, false, nil
	}

	if err != nil {
		return models.Vehicle{}, false, err
	}

	var vehicle models.Vehicle

	if err := json.Unmarshal(data, &vehicle); err != nil {
		return models.Vehicle{}, false, err
	}

	return vehicle, true, nil
}

func (c *RedisVehicleCache) Set(
	ctx context.Context,
	vehicle models.Vehicle,
) error {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	data, err := json.Marshal(vehicle)
	if err != nil {
		return err
	}

	return c.client.Set(
		ctx,
		vehicleCacheKey(vehicle.ID),
		data,
		c.ttl,
	).Err()
}
