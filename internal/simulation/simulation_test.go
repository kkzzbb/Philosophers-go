package simulation

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/kkzzbb/Philosophers-go/internal/config"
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