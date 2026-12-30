package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kkzzbb/Philosophers-go/internal/config"
	"github.com/kkzzbb/Philosophers-go/internal/simulation"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		fmt.Fprintln(os.Stderr, "usage: philosophers [-n 5] [-die 800ms] [-eat 200ms] [-sleep 200ms] [-meals 0]")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stats := simulation.Run(ctx, cfg, os.Stdout)

	fmt.Println("---------Simulation Summary--------")
	switch {
	case stats.Died:
		fmt.Printf("Outcome: Philosopher %d starved\n", stats.DeadPhiloID)
	case ctx.Err() != nil:
		fmt.Println("Outcome: Interrupted (no deaths)")
	default:
		fmt.Println("Outcome: Completed cleanly (no deaths)")
	}
	fmt.Printf("Avg wait: %v | Max wait: %v\n", stats.AvgWait().Round(1000), stats.MaxWait.Round(1000))
	for id := 1; id <= cfg.NumPhilos; id++ {
		fmt.Printf(" Philo %d: %d meals\n", id, stats.MealsByPhilo[id])
	}
}
