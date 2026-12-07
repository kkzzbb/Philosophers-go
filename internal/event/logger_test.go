package event

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestLoggerStopsPrintingAfterDeath(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, 10)
	go logger.Run()

	logger.SendEvent(Event{Timestamp: 10*time.Millisecond, PhiloID: 1, Type: EventEating, WaitTime: 5*time.Millisecond})
	logger.SendEvent(Event{Timestamp: 50*time.Millisecond, PhiloID: 2, Type: EventDied})
	logger.SendEvent(Event{Timestamp: 60*time.Millisecond, PhiloID: 1, Type: EventSleeping})

	stats := logger.Close()

	output := buf.String()
	if strings.Contains(output, string(EventSleeping)) {
		t.Errorf("expected no logs after death, got:\n%s", output)
	}
	if !stats.Died || stats.DeadPhiloID != 2 {
		t.Errorf("expected Died=ture for philo 2, got %+v", stats)
	}
	if stats.MealsByPhilo[1] != 1 {
		t.Errorf("expected 1 meal for philo 1, got %d", stats.MealsByPhilo[1])
	}
	if stats.MaxWait != 5*time.Millisecond {
		t.Errorf("expected MaxWait=5ms, got %v", stats.MaxWait)
	}
}