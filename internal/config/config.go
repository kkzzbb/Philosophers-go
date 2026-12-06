package config

import (
	"errors"
	"flag"
	"io"
	"time"
)

// Simulation parameters for the dining philosophers problem.
type Config struct {
	NumPhilos   int
	TimeToDie   time.Duration
	TimeToEat   time.Duration
	TimeToSleep time.Duration
	MaxMeals    int
}

// Parse command line arguments into a Config struct.
func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("philosophers", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var cfg Config
	fs.IntVar(&cfg.NumPhilos, "n", 5, "number of philosophers")
	fs.DurationVar(&cfg.TimeToDie, "die", 800*time.Millisecond, "time until a philosopher starves")
	fs.DurationVar(&cfg.TimeToEat, "eat", 200*time.Millisecond, "time spent eating")
	fs.DurationVar(&cfg.TimeToSleep, "sleep", 200*time.Millisecond, "time spent sleeping")
	fs.IntVar(&cfg.MaxMeals, "meals", 0, "optional meal limit per philosopher (0 = unlimited)")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks that all simulation parameters are logically valid.
func (c Config) Validate() error {
	if c.NumPhilos < 1 {
		return errors.New("number of philosophers must be at least 1")
	}
	if c.TimeToDie <= 0 || c.TimeToEat <= 0 || c.TimeToSleep <= 0 {
		return errors.New("durations (die, eat, sleep) must be positive")
	}
	if c.MaxMeals < 0 {
		return errors.New("max meals cannot be negative")
	}
	return nil
}
