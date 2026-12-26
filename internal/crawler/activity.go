package crawler

import (
	"context"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
)

const (
	quietPeriod  = 800 * time.Millisecond
	maxQuietWait = 12 * time.Second
	quietCheck   = 100 * time.Millisecond
)

type activity struct {
	mu      sync.Mutex
	pending map[network.RequestID]bool
	changed time.Time
}

func newActivity() *activity {
	return &activity{pending: map[network.RequestID]bool{}, changed: time.Now()}
}

func (a *activity) observe(event any) {
	a.mu.Lock()
	defer a.mu.Unlock()

	switch e := event.(type) {
	case *network.EventRequestWillBeSent:
		a.pending[e.RequestID] = true
	case *network.EventLoadingFinished:
		delete(a.pending, e.RequestID)
	case *network.EventLoadingFailed:
		delete(a.pending, e.RequestID)
	default:
		return
	}
	a.changed = time.Now()
}

func (a *activity) quiet() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.pending) == 0 && time.Since(a.changed) >= quietPeriod
}

func (a *activity) wait(ctx context.Context) error {
	a.mu.Lock()
	a.changed = time.Now()
	a.mu.Unlock()

	deadline := time.Now().Add(maxQuietWait)
	for !a.quiet() && time.Now().Before(deadline) {
		if err := sleep(ctx, quietCheck); err != nil {
			return err
		}
	}
	return ctx.Err()
}
