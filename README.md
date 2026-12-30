# Philosophers (Go)

A mutex-free Go refactor of the classic Dining Philosophers concurrency problem, originally implemented in C with `pthreads` and mutexes.

## Architecture

Instead of protecting shared fork state with mutexes, this implementation uses Go's CSP concurrency model (**Host / Arbitrator Pattern**):

```text
┌──────────────────────┐    Request / Release    ┌──────────────────────────────┐
│  Philosophers (×N)   │ ──────────────────────► │  Host / Arbitrator (×1)      │
│                      │ ◄────────────────────── │  • Owns forks []bool         │
│  • Per-philo timer   │    Grant pair (reply)   │  • FIFO queue + reservation  │
└──────────┬───────────┘                         └──────────────────────────────┘
           │
           │ Event (events ch)
           ▼
┌──────────────────────┐                         ┌──────────────────────────────┐
│  Logger (×1)         │ ──────────────────────► │  stdout + Runtime Summary    │
│  • Zero mutexes      │                         │  • Meals, avg/max wait       │
└──────────────────────┘                         └──────────────────────────────┘
```

## Architecture Decisions

* **Host / Arbitrator Pattern:** Centralizing fork ownership in a single Host goroutine guarantees deadlock freedom (forks are only granted atomically in pairs) and prevents queue jumping (via a FIFO wait queue with fork reservation) without shared-memory locking.
* **Staggered Start:** Even-numbered philosophers wait briefly (up to 5ms) before their first request. If everyone asks at once, reservations can chain around the table and make philosophers eat one at a time, which could starve someone even with safe timings.
* **Timer-Based Starvation Detection:**	Replaces polling monitor threads with per-philosopher `time.Timer` instances inside `select` loops, combined with `context.WithCancel` for immediate, clean shutdown.
* **Serialized Logger & Stats:** A dedicated Logger goroutine consumes events over a buffered channel, preventing interleaved stdout and collecting runtime wait/meal metrics without mutexes.

## Limitations

FIFO order prevents queue jumping, but it does not guarantee a maximum waiting time. When `-die` leaves only about 10ms of slack (for example `-n 4 -die 410ms -eat 200ms -sleep 200ms`), small scheduling delays can still cause a death.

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