package simulation

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/kkzzbb/Philosophers-go/internal/config"
	"github.com/kkzzbb/Philosophers-go/internal/event"
	"github.com/kkzzbb/Philosophers-go/internal/host"
	"github.com/kkzzbb/Philosophers-go/internal/philosopher"
)

// Run executes the full Dining Philosophers simulation and returns collected stats.
func Run(parentCtx context.Context, cfg config.Config, out io.Writer) event.Stats {
	simCtx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	logger := event.NewLogger(out, cfg.NumPhilos*4)
	go logger.Run()

	h := host.New(cfg.NumPhilos)
	var hostWG sync.WaitGroup
	hostWG.Add(1)
	go func() {
		defer hostWG.Done()
		h.Run(simCtx)
	}()

	startTime := time.Now()
	var philoWG sync.WaitGroup
	for id := 1; id <= cfg.NumPhilos; id++ {
		p := philosopher.New(id, cfg, h, logger, startTime)
		philoWG.Add(1)
		go func() {
			defer philoWG.Done()
			p.Run(simCtx, cancel)
		}()
	}

	philoWG.Wait()

	cancel()
	hostWG.Wait()

	return logger.Close()
}
