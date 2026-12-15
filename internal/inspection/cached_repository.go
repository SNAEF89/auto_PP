package inspection

import (
	"context"
	"log"
)

type CachedVehicleRepository struct {
	repo  VehicleRepository
	cache VehicleCache
}

func NewCachedVehicleRepository(
	repo VehicleRepository,
	cache VehicleCache,
) *CachedVehicleRepository {
	return &CachedVehicleRepository{
		repo:  repo,
		cache: cache,
	}
}

func (r *CachedVehicleRepository) Create(
	ctx context.Context,
	vehicle *Vehicle,
) error {
	return r.repo.Create(ctx, vehicle)
}

func (r *CachedVehicleRepository) GetAll(
	ctx context.Context,
) ([]Vehicle, error) {
	return r.repo.GetAll(ctx)
}

func (r *CachedVehicleRepository) GetByID(
	ctx context.Context,
	id int64,
) (Vehicle, error) {
	vehicle, found, err := r.cache.Get(ctx, id)

	if err != nil {
		log.Printf("Redis read error: %v", err)
	}

	if err == nil && found {
		log.Printf("Redis CACHE HIT: vehicle %d", id)
		return vehicle, nil
	}

	log.Printf("Redis CACHE MISS: vehicle %d", id)

	vehicle, err = r.repo.GetByID(ctx, id)
	if err != nil {
		return Vehicle{}, err
	}

	if err := r.cache.Set(ctx, vehicle); err != nil {
		log.Printf("Redis write error: %v", err)
	}

	return vehicle, nil
}
