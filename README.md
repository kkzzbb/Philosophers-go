# Philosophers (Go)

A mutex-free Go refactor of the classic Dining Philosophers concurrency problem, originally implemented in C with `pthreads` and mutexes.

## Architecture

Instead of protecting shared fork state with mutexes, this implementation uses Go's CSP concurrency model (**Host / Arbitrator Pattern**):

```text
  Philosophers (N goroutines)
     │  ▲             │
     │  │ Request /   │ Event (log + wait time)
     │  │ Release     ▼
     ▼  │          Logger (1 goroutine) ──► stdout + Stats
  Host (1 goroutine)
  (exclusively owns forks []bool)

## Architecture Decisions

- Why Host / Arbitrator
	Centralizing fork ownership in a single Host goroutine guarantees deadlock freedom (forks are only granted atomically in pairs) and fairness (via a FIFO wait queue) without shared-memory locking.
	Replaces polling monitor threads with per-philosopher `time.Timer` instances inside `select` loops, combined with `context.WithCancel` for immediate shutdown.

## Quick Start

```bash
# Build binary
make build

# Run with 5 philosophers, 3 meals each
./bin/philosophers -n 5 -die 800ms -eat 200ms -sleep 200ms -meals 3

# Run single philosopher edge case
./bin/philosophers -n 1 -die 300ms

# Run full test suite with Go's race detector
make race
```