package cache

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"auto_PP/inspection-service/internal/models"
)

type repoStub struct {
	vehicle models.Vehicle
	calls   int
	id      int64
	err     error
}

func (r *repoStub) Create(ctx context.Context, vehicle *models.Vehicle) error {
	if r.err != nil {
		return r.err
	}
	vehicle.ID = r.vehicle.ID
	return nil
}
func (r *repoStub) GetAll(context.Context) ([]models.Vehicle, error) {
	return []models.Vehicle{r.vehicle}, r.err
}
func (r *repoStub) GetByID(ctx context.Context, id int64) (models.Vehicle, error) {
	r.calls++
	r.id = id
	return r.vehicle, r.err
}

type cacheStub struct {
	vehicle        models.Vehicle
	found          bool
	getErr, setErr error
	gets, sets     int
	id             int64
	stored         models.Vehicle
}

func (c *cacheStub) Get(ctx context.Context, id int64) (models.Vehicle, bool, error) {
	c.gets++
	c.id = id
	return c.vehicle, c.found, c.getErr
}
func (c *cacheStub) Set(ctx context.Context, vehicle models.Vehicle) error {
	c.sets++
	c.stored = vehicle
	return c.setErr
}

func TestCachedRepositoryGetByID(t *testing.T) {
	vehicle := models.Vehicle{ID: 7, VIN: "XTA219010N0123456", Brand: "Lada"}
	redisErr := errors.New("Redis unavailable")
	for _, tc := range []struct {
		name                      string
		found                     bool
		cacheErr, setErr, repoErr error
		reads, writes             int
	}{
		{"cache hit", true, nil, nil, nil, 0, 0},
		{"cache miss", false, nil, nil, nil, 1, 1},
		{"Redis read error", false, redisErr, nil, nil, 1, 1},
		{"Redis write error", false, nil, redisErr, nil, 1, 1},
		{"vehicle missing", false, nil, nil, models.ErrVehicleNotFound, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repoStub{vehicle: vehicle, err: tc.repoErr}
			c := &cacheStub{vehicle: vehicle, found: tc.found, getErr: tc.cacheErr, setErr: tc.setErr}
			got, err := NewCachedVehicleRepository(repo, c).GetByID(context.Background(), 7)
			if !errors.Is(err, tc.repoErr) || c.gets != 1 || c.id != 7 || repo.calls != tc.reads || c.sets != tc.writes {
				t.Fatalf("item=%+v, error=%v, repo=%+v, cache=%+v", got, err, repo, c)
			}
			if err == nil && got != vehicle {
				t.Fatalf("unexpected vehicle: %+v", got)
			}
			if tc.reads > 0 && repo.id != 7 {
				t.Fatalf("unexpected id: %d", repo.id)
			}
			if tc.writes > 0 && c.stored != vehicle {
				t.Fatalf("unexpected cached item: %+v", c.stored)
			}
		})
	}
}

func TestCachedRepositoryDelegates(t *testing.T) {
	ctx := context.Background()
	vehicle := models.Vehicle{ID: 7, VIN: "XTA219010N0123456"}
	repo := &repoStub{vehicle: vehicle}
	c := &cacheStub{}
	r := NewCachedVehicleRepository(repo, c)
	item := vehicle
	item.ID = 0
	if err := r.Create(ctx, &item); err != nil || item.ID != 7 {
		t.Fatalf("item=%+v, error=%v", item, err)
	}
	list, err := r.GetAll(ctx)
	if err != nil || !reflect.DeepEqual(list, []models.Vehicle{vehicle}) || c.gets != 0 || c.sets != 0 {
		t.Fatalf("list=%+v, error=%v", list, err)
	}
	repo.err = models.ErrDuplicateVIN
	if err := r.Create(ctx, &item); !errors.Is(err, repo.err) {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := r.GetAll(ctx); !errors.Is(err, repo.err) {
		t.Fatalf("unexpected error: %v", err)
	}
}
