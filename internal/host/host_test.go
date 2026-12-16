package host

import (
	"context"
	"testing"
	"time"
)

func TestHostBlocksAdjacentUntilRelease(t *testing.T) {
	ctx, h := startTestHost(t, 5)
	
	r1, ok := h.Request(ctx, 1)
	if !ok {
		t.Fatal("failed to queue philo 1")
	}
	waitForGrant(t, r1)

	r2, ok := h.Request(ctx, 2)
	if !ok {
		t.Fatal("failed to queue philo 2")
	}
	select {
	case <-r2:
		t.Fatal("philo 2 should not be granted while philo 1 holds fork 1")
	case <-time.After(30 * time.Millisecond):
	}

	h.Release(ctx, 1)
	waitForGrant(t, r2)
	h.Release(ctx, 2)
}

func TestHostAllowsConcurrentNonAdjacent(t *testing.T) {
	ctx, h := startTestHost(t, 5)

	r1, ok := h.Request(ctx, 1)
	if !ok {
		t.Fatal("failed to queue philo 1")
	}
	r3, ok := h.Request(ctx, 3)
	if !ok {
		t.Fatal("failed to queue philo 3")
	}
	
	waitForGrant(t, r1)
	waitForGrant(t, r3)

	h.Release(ctx, 1)
	h.Release(ctx, 3)
}

func TestHostSinglePhilosopherNeverGetsForks(t *testing.T) {
	ctx, h := startTestHost(t, 1)

	r1, ok := h.Request(ctx, 1)
	if !ok {
		t.Fatal("failed to queue philo 1")
	}
	select {
	case <- r1:
		t.Fatal("single philosopher must not be granted forks")
	case <- time.After(50 * time.Millisecond):
	}
}

func TestHostPreventsQueueJumping(t *testing.T) {
	ctx, h := startTestHost(t, 5)

	r5, ok := h.Request(ctx, 5)
	if !ok {
		t.Fatal("failed to queue philo 5")
	}
	waitForGrant(t, r5)

	r2, ok := h.Request(ctx, 2)
	if !ok {
		t.Fatal("failed to queue philo 2")
	}
	waitForGrant(t, r2)

	r4, ok := h.Request(ctx, 4)
	if !ok {
		t.Fatal("failed to queue philo 4")
	}
	r3, ok := h.Request(ctx, 3)
	if !ok {
		t.Fatal("failed to queue philo 3")
	}

	h.Release(ctx, 2)
	select {
	case <-r3:
		t.Fatal("philo 3 jumped the queue ahead of philo 4")
	default:
	}

	h.Release(ctx, 5)
	waitForGrant(t, r4)

	h.Release(ctx, 4)
	waitForGrant(t, r3)
	
	h.Release(ctx, 3)
}

func waitForGrant(t *testing.T, ch <-chan struct{}) {
	t.Helper()

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for fork grant")
	}
}

func startTestHost(t *testing.T, n int) (context.Context, *Host) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	h := New(n)
	done := make(chan struct{})

	go func() {
		defer close(done)
		h.Run(ctx)
	}()

	t.Cleanup(func() {
		cancel()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("host goroutine did not stop")
		}
	})

	return ctx, h
}