package inspection

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type VehicleCache interface {
	Get(ctx context.Context, id int64) (Vehicle, bool, error)
	Set(ctx context.Context, vehicle Vehicle) error
}

type RedisVehicleCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisVehicleCache(
	client *redis.Client,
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
) (Vehicle, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	data, err := c.client.Get(
		ctx,
		vehicleCacheKey(id),
	).Bytes()

	if errors.Is(err, redis.Nil) {
		return Vehicle{}, false, nil
	}

	if err != nil {
		return Vehicle{}, false, err
	}

	var vehicle Vehicle

	if err := json.Unmarshal(data, &vehicle); err != nil {
		return Vehicle{}, false, err
	}

	return vehicle, true, nil
}

func (c *RedisVehicleCache) Set(
	ctx context.Context,
	vehicle Vehicle,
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
