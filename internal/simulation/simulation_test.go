package simulation

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"
	"go.uber.org/goleak"

	"github.com/kkzzbb/Philosophers-go/internal/config"
	"github.com/kkzzbb/Philosophers-go/internal/event"
)

func TestSinglePhilosopherDies(t *testing.T) {
	cfg := config.Config {
		NumPhilos:   1,
		TimeToDie:   60 * time.Millisecond,
		TimeToEat:   20 * time.Millisecond,
		TimeToSleep: 20 * time.Millisecond,
	}

	var buf bytes.Buffer
	stats := Run(context.Background(), cfg, &buf)

	if !stats.Died || stats.DeadPhiloID != 1 {
		t.Fatalf("expected philosopher 1 to die, got %+v", stats)
	}
}

func TestAllPhilosophersReachMealQuotaWithoutDeath(t *testing.T) {
	cfg := config.Config {
		NumPhilos:   5,
		TimeToDie:   400 * time.Millisecond,
		TimeToEat:   30 * time.Millisecond,
		TimeToSleep: 30 * time.Millisecond,
		MaxMeals:		 3,
	}

	var buf bytes.Buffer
	stats := Run(context.Background(), cfg, &buf)

	if stats.Died {
		t.Fatalf("expected zero deaths, but philo %d died\nlogs:\n%s", stats.DeadPhiloID, buf.String())
	}
	for id := 1; id <= cfg.NumPhilos; id++ {
		if stats.MealsByPhilo[id] < cfg.MaxMeals {
			t.Errorf("philo %d ate %d meals, want at least %d", id, stats.MealsByPhilo[id], cfg.MaxMeals)
		}
	}
}

// Uses the README example. Starvation depended on goroutine start order,
// so a single run could pass by luck; many runs make a regression visible.
func TestReadmeExampleNeverStarves(t *testing.T) {
	cfg := config.Config{
		NumPhilos:   5,
		TimeToDie:   800 * time.Millisecond,
		TimeToEat:   200 * time.Millisecond,
		TimeToSleep: 200 * time.Millisecond,
		MaxMeals:    3,
	}

	const runs = 20
	results := make(chan event.Stats, runs)
	for i := 0; i < runs; i++ {
		go func() {
			results <- Run(context.Background(), cfg, io.Discard)
		}()
	}

	deaths := 0
	for i := 0; i < runs; i++ {
		if stats := <-results; stats.Died {
			deaths++
		}
	}
	if deaths > 0 {
		t.Errorf("a philosopher starved in %d of %d runs", deaths, runs)
	}
}

func TestTightTimerCausesPromptDeath(t *testing.T) {
	cfg := config.Config{
		NumPhilos:   4,
		TimeToDie:   50 * time.Millisecond,
		TimeToEat:   100 * time.Millisecond,
		TimeToSleep: 50 * time.Millisecond,
	}

	var buf bytes.Buffer
	start := time.Now()
	stats := Run(context.Background(), cfg, &buf)
	elapsed := time.Since(start)

	if !stats.Died {
		t.Fatal("expected a philosopher to die under impossible timers")
	}
	if elapsed > 300*time.Millisecond {
		t.Errorf("simulation took too long to terminate after death: %v", elapsed)
	}
}

func TestSimulationStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cfg := config.Config {
		NumPhilos: 		5,
		TimeToDie: 		800 * time.Millisecond,
		TimeToEat: 		200 * time.Millisecond,
		TimeToSleep:  200 * time.Millisecond,
		// MealLimit: 0 (unlimited)
	}

	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(ctx, cfg, &buf)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("simulation Run did not return after context cancellation")
	}
	
}

func TestSimulationStopsOnDeath(t *testing.T) {
	cfg := config.Config{
		NumPhilos:		1,
		TimeToDie:		80 * time.Millisecond,
		TimeToEat:		50 * time.Millisecond,
		TimeToSleep:  50 * time.Millisecond,
	}

	var buf bytes.Buffer
	done := make(chan event.Stats, 1)
	go func() {
		done <- Run(context.Background(), cfg, &buf)
	}()

	select {
	case stats := <-done:
		if !stats.Died {
			t.Fatal("expected a philosopher to die")
		}
	case <-time.After(time.Second):
		t.Fatal("simulation Run hung after philosopher died")
	}
}

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}