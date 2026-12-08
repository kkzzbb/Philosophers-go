package host

import (
	"context"
	"testing"
	"time"
)

func TestHostPreventsAdjacentConflict(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h := New(5)
	go h.Run(ctx)

	r1, ok := h.Request(ctx, 1)
	if !ok {
		t.Fatal("failed to queue request for philo 1")
	}
	select {
	case <- r1:
	case <- time.After(100*time.Millisecond):
		t.Fatal("expected philo 1 to get forks")
	}

	r2, _ := h.Request(ctx, 2)
	select {
	case <- r2:
		t.Fatal("adjacent philo 2 should not get forks while philo 1 holds them")
	case <- time.After(30*time.Millisecond):
	}

	h.Release(ctx, 1)
	select {
	case <- r2:
	case <- time.After(100*time.Millisecond):
		t.Fatal("expected philo 2 to get forks after philo 1 released")
	}
}

func TestHostAllowsNonAdjacentConcurrentAccess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h := New(5)
	go h.Run(ctx)

	r1, _ := h.Request(ctx, 1)
	select {
	case <- r1:
	case <- time.After(100*time.Millisecond):
		t.Fatal("expected philo 1 to get forks")
	}

	r3, _ := h.Request(ctx, 3)
	select {
	case <- r3:
	case <- time.After(100*time.Millisecond):
		t.Fatal("expected non-adjacent philo 3 to get forks concurrently")
	}
}

func TestHostSinglePhilosopherNeverGetsForks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h := New(1)
	go h.Run(ctx)

	r1, _ := h.Request(ctx, 1)
	select {
	case <- r1:
		t.Fatal("single philosopher should never acquire two forks")
	case <- time.After(40*time.Millisecond):
	}
}

func TestHostPreventsQueueJumping(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h := New(5)
	go h.Run(ctx)

	r5, _ := h.Request(ctx, 5)
	<-r5
	r2, _ := h.Request(ctx, 2)
	<-r2

	r4, _ := h.Request(ctx, 4)
	r3, _ := h.Request(ctx, 3)

	h.Release(ctx, 2)
	select {
	case <-r3:
		t.Fatal("philo 3 jumped the queue ahead of philo 4")
	case <-time.After(30 * time.Millisecond):
	}

	h.Release(ctx, 5)
	select {
	case <-r4:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("expected philo 4 to get forks after philo 5 released")
	}
}