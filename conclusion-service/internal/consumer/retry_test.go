package consumer

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryConsumerAfterFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	attempts := 0
	retryConsumer(ctx, 0, func(ctx context.Context) error {
		attempts++
		if attempts == 3 {
			cancel()
			return context.Canceled
		}
		return errors.New("broker unavailable")
	})
	if attempts != 3 {
		t.Fatalf("attempts=%d, want 3", attempts)
	}
}

func TestRetryConsumerStopsDuringDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	attempt := make(chan struct{})
	go func() {
		defer close(done)
		retryConsumer(ctx, time.Hour, func(context.Context) error {
			close(attempt)
			return errors.New("broker unavailable")
		})
	}()
	select {
	case <-attempt:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("no attempt to connect")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("retry did not stop after cancellation")
	}
}
