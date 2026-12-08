package philosopher

import (
	"context"
	"time"

	"github.com/kkzzbb/Philosophers-go/internal/config"
	"github.com/kkzzbb/Philosophers-go/internal/event"
	"github.com/kkzzbb/Philosophers-go/internal/host"
)

type Philosopher struct {
	id        int
	cfg       config.Config
	host      *host.Host
	logger    *event.Logger
	startTime time.Time
}

// New creates a Philosopher with 1-based ID
func New(id int, cfg config.Config, h *host.Host, l *event.Logger, start time.Time) *Philosopher {
	return &Philosopher{
		id:        id,
		cfg:       cfg,
		host:      h,
		logger:    l,
		startTime: start,
	}
}

// Run executes the think -> request -> eat -> sleep loop until death, meal quota, or cancellation.
func (p *Philosopher) Run(ctx context.Context, onDeath context.CancelFunc) {
	deathTimer := time.NewTimer(p.cfg.TimeToDie)
	defer deathTimer.Stop()

	meals := 0
	for {
		p.sendEvent(event.EventThinking, 0)

		waitStart := time.Now()
		replyCh, ok := p.host.Request(ctx, p.id)
		if !ok {
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-deathTimer.C:
			p.die(onDeath)
			return
		case <-replyCh:
		}

		waitTime := time.Since(waitStart)
		p.sendEvent(event.EventTookForks, 0)

		resetTimer(deathTimer, p.cfg.TimeToDie)
		p.sendEvent(event.EventEating, waitTime)

		if !p.waitFor(ctx, p.cfg.TimeToEat, deathTimer, onDeath) {
			p.host.Release(ctx, p.id)
			return
		}

		p.host.Release(ctx, p.id)

		meals++
		if p.cfg.MaxMeals > 0 && meals >= p.cfg.MaxMeals {
			return
		}

		p.sendEvent(event.EventSleeping, 0)
		if !p.waitFor(ctx, p.cfg.TimeToSleep, deathTimer, onDeath) {
			return
		}
	}
}

func (p *Philosopher) waitFor(
	ctx context.Context, d time.Duration, deathTimer *time.Timer,
	onDeath context.CancelFunc,
) bool {
	actionTimer := time.NewTimer(d)
	defer actionTimer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-deathTimer.C:
		p.die(onDeath)
		return false
	case <-actionTimer.C:
		return true
	}
}

func (p *Philosopher) die(onDeath context.CancelFunc) {
	p.sendEvent(event.EventDied, 0)
	onDeath()
}

func (p *Philosopher) sendEvent(evType event.EventType, wait time.Duration) {
	p.logger.SendEvent(event.Event{
		Timestamp: time.Since(p.startTime),
		PhiloID:   p.id,
		Type:      evType,
		WaitTime:  wait,
	})
}

func resetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}
