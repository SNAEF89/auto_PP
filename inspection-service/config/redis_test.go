package config

import (
	"testing"
	"time"
)

func TestNewRedisClient(t *testing.T) {
	for _, tc := range []struct{ address, want string }{
		{"", "127.0.0.1:6379"},
		{"redis:6379", "redis:6379"},
	} {
		t.Setenv("REDIS_ADDRESS", tc.address)
		client := NewRedisClient()
		opts := client.Options()
		if opts.Addr != tc.want || opts.DB != 0 || opts.DialTimeout != 500*time.Millisecond || !opts.ContextTimeoutEnabled {
			t.Errorf("wrong Redis options: %+v", opts)
		}
		client.Close()
	}
}
