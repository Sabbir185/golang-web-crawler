package crawler

import (
	"context"
	"sync"
	"time"
)

type pacer struct {
	mu    sync.Mutex
	delay time.Duration
	next  map[string]time.Time
}

func newPacer(delay time.Duration) *pacer {
	return &pacer{delay: delay, next: map[string]time.Time{}}
}

func (p *pacer) wait(ctx context.Context, host string) error {
	return sleep(ctx, time.Until(p.reserve(host)))
}

func (p *pacer) reserve(host string) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for known, next := range p.next {
		if next.Before(now) && known != host {
			delete(p.next, known)
		}
	}
	slot := p.next[host]
	if slot.Before(now) {
		slot = now
	}
	p.next[host] = slot.Add(p.delay)
	return slot
}

func (p *pacer) hold(host string, pause time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if until := time.Now().Add(pause); until.After(p.next[host]) {
		p.next[host] = until
	}
}

func sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
