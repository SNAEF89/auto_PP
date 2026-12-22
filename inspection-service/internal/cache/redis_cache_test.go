package cache

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"auto_PP/inspection-service/internal/models"
	"github.com/redis/go-redis/v9"
)

type redisStub struct {
	key               string
	value             interface{}
	ttl               time.Duration
	readValue         string
	readErr, writeErr error
	hasDeadline       bool
}

func (s *redisStub) Get(ctx context.Context, key string) *redis.StringCmd {
	s.key = key
	_, s.hasDeadline = ctx.Deadline()
	cmd := redis.NewStringCmd(ctx, "get", key)
	cmd.SetVal(s.readValue)
	cmd.SetErr(s.readErr)
	return cmd
}

func (s *redisStub) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) *redis.StatusCmd {
	s.key, s.value, s.ttl = key, value, ttl
	_, s.hasDeadline = ctx.Deadline()
	cmd := redis.NewStatusCmd(ctx, "set", key)
	cmd.SetErr(s.writeErr)
	return cmd
}

func TestRedisVehicleCacheGet(t *testing.T) {
	failure := errors.New("Redis unavailable")
	vehicle := models.Vehicle{ID: 7, VIN: "XTA219010N0123456", PlateNumber: "А123ВС59", Brand: "Lada", Model: "Granta"}
	data, err := json.Marshal(vehicle)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, data     string
		readErr        error
		found, wantErr bool
	}{
		{"cache hit", string(data), nil, true, false},
		{"cache miss", "", redis.Nil, false, false},
		{"connection error", "", failure, false, true},
		{"invalid stored JSON", "{", nil, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &redisStub{readValue: tc.data, readErr: tc.readErr}
			c := NewRedisVehicleCache(stub, 5*time.Minute)
			got, found, err := c.Get(context.Background(), 7)
			if found != tc.found || (err != nil) != tc.wantErr {
				t.Fatalf("found=%v, error=%v", found, err)
			}
			if tc.readErr == failure && !errors.Is(err, failure) {
				t.Fatalf("error=%v", err)
			}
			if found && !reflect.DeepEqual(got, vehicle) {
				t.Fatalf("vehicle=%+v", got)
			}
			if stub.key != "vehicle:7" || !stub.hasDeadline {
				t.Fatalf("wrong Redis request: %+v", stub)
			}
		})
	}
}

func TestRedisVehicleCacheSet(t *testing.T) {
	vehicle := models.Vehicle{ID: 7, Brand: "Lada", Model: "Granta"}
	failure := errors.New("Redis unavailable")
	for _, wantErr := range []error{nil, failure} {
		stub := &redisStub{writeErr: wantErr}
		c := NewRedisVehicleCache(stub, 5*time.Minute)
		if err := c.Set(context.Background(), vehicle); !errors.Is(err, wantErr) {
			t.Fatalf("error=%v, want %v", err, wantErr)
		}
		data, ok := stub.value.([]byte)
		var got models.Vehicle
		if !ok || json.Unmarshal(data, &got) != nil || !reflect.DeepEqual(got, vehicle) {
			t.Fatalf("stored value=%v", stub.value)
		}
		if stub.key != "vehicle:7" || stub.ttl != 5*time.Minute || !stub.hasDeadline {
			t.Fatalf("wrong Redis write: %+v", stub)
		}
	}
}
