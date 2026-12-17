package event

import (
	"fmt"
	"io"
	"time"
)

type EventType string

const (
	EventTookForks EventType = "has taken forks"
	EventEating    EventType = "is eating"
	EventSleeping  EventType = "is sleeping"
	EventThinking  EventType = "is thinking"
	EventDied      EventType = "died"
)

// Event represents a timestamped event in the simulation.
type Event struct {
	Timestamp time.Duration
	PhiloID   int
	Type      EventType
	WaitTime  time.Duration
}

// Stats stores simulation metrics, including meals, waiting times, and death info.
type Stats struct {
	MealsByPhilo map[int]int
	MaxWait      time.Duration
	TotalWait    time.Duration
	WaitCount    int
	Died         bool
	DeadPhiloID  int
}

// Average time philosophers waited for forks.
func (s Stats) AvgWait() time.Duration {
	if s.WaitCount == 0 {
		return 0
	}
	return s.TotalWait / time.Duration(s.WaitCount)
}

// Logger processes events, writes logs, and collects stats in a single goroutine.
type Logger struct {
	out    io.Writer
	events chan Event
	done   chan Stats
}

// NewLogger creates a Logger writing to out.
func NewLogger(out io.Writer, bufferSize int) *Logger {
	return &Logger{
		out:    out,
		events: make(chan Event, bufferSize),
		done:   make(chan Stats, 1),
	}
}

// Run processes events, prints logs, collects statistics, and stops logging after a death event.
func (l *Logger) Run() {
	stats := Stats{
		MealsByPhilo: make(map[int]int),
	}
	stopped := false

	for ev := range l.events {
		if stopped {
			continue
		}
		fmt.Fprintf(l.out, "%6dms %d %s \n", ev.Timestamp.Milliseconds(), ev.PhiloID, ev.Type)

		switch ev.Type {
		case EventEating:
			stats.MealsByPhilo[ev.PhiloID]++
			stats.TotalWait += ev.WaitTime
			stats.WaitCount++
			if ev.WaitTime > stats.MaxWait {
				stats.MaxWait = ev.WaitTime
			}
		case EventDied:
			stats.Died = true
			stats.DeadPhiloID = ev.PhiloID
			stopped = true
		}
	}

	l.done <- stats
	close(l.done)
}

// SendEvent sends an event to the logger for processing.
func (l *Logger) SendEvent(ev Event) {
	l.events <- ev
}

// Close stops receiving events, waits for processing to finish, and returns the final stats.
func (l *Logger) Close() Stats {
	close(l.events)
	return <-l.done
}
