package host

import "context"

// Request represents a philosopher asking the Host for both adjacent forks.
type Request struct {
	PhiloID  int
	Grant    chan struct{}
	enqueued chan struct{}
}

// releaseRequest represents a philosopher's request to return its fork.
// The Host closes done after releasing the forks and re-evaluating queued requests.
type releaseRequest struct {
	PhiloID int
	done    chan struct{}
}

// Host owns the state of all forks inside a single goroutine.
type Host struct {
	numPhilos int
	reqCh     chan Request
	relCh     chan releaseRequest
}

// New creates a Host for n philosophers.
func New(numPhilos int) *Host {
	return &Host{
		numPhilos: numPhilos,
		reqCh:     make(chan Request, numPhilos),
		relCh:     make(chan releaseRequest, numPhilos),
	}
}

// Run processes fork requests and releases until ctx is canceled.
func (h *Host) Run(ctx context.Context) {
	forks := make([]bool, h.numPhilos)
	var queue []Request

	tryGrant := func() {
		if h.numPhilos < 2 {
			return
		}
		reserved := make([]bool, h.numPhilos)
		remaining := make([]Request, 0, len(queue))

		for _, req := range queue {
			left := req.PhiloID - 1
			right := req.PhiloID % h.numPhilos

			if !forks[left] && !forks[right] && !reserved[left] && !reserved[right] {
				forks[left] = true
				forks[right] = true
				req.Grant <- struct{}{}
			} else {
				reserved[left] = true
				reserved[right] = true
				remaining = append(remaining, req)
			}
		}
		queue = remaining
	}

	for {
		select {
		case <-ctx.Done():
			return
		case req := <-h.reqCh:
			queue = append(queue, req)
			close(req.enqueued)
			tryGrant()
		case rel := <-h.relCh:
			left := rel.PhiloID - 1
			right := rel.PhiloID % h.numPhilos
			forks[left] = false
			forks[right] = false
			tryGrant()
			close(rel.done)
		}
	}
}

// Request asks the Host for both forks and returns a channel that fires when granted.
func (h *Host) Request(ctx context.Context, philoID int) (<-chan struct{}, bool) {
	grant := make(chan struct{}, 1)
	enqueued := make(chan struct{})

	req := Request{
		PhiloID:  philoID,
		Grant:    grant,
		enqueued: enqueued,
	}

	select {
	case h.reqCh <- req:
	case <-ctx.Done():
		return nil, false
	}

	select {
	case <-enqueued:
		return grant, true
	case <-ctx.Done():
		return nil, false
	}
}

// Release returns both forks held by philoID back to the Host.
func (h *Host) Release(ctx context.Context, philoID int) {
	done := make(chan struct{})

	select {
	case h.relCh <- releaseRequest{
		PhiloID: philoID,
		done:    done,
	}:
	case <-ctx.Done():
		return
	}

	select {
	case <-done:
	case <-ctx.Done():
	}
}
