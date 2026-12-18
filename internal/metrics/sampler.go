package metrics

import (
	"context"
	"log/slog"
	"time"
)

// Sampler drives a Collector on a fixed tick and publishes snapshots.
type Sampler struct {
	collector Collector
	interval  time.Duration
}

// NewSampler creates a sampler with the given refresh interval.
func NewSampler(c Collector, interval time.Duration) *Sampler {
	if interval <= 0 {
		interval = time.Second
	}
	return &Sampler{collector: c, interval: interval}
}

// Run blocks until ctx is cancelled, calling publish for every snapshot.
// publish is called from this goroutine; callers must marshal UI work onto the
// Fyne main thread themselves.
func (s *Sampler) Run(ctx context.Context, publish func(Snapshot)) {
	// Warm up the process cache so the first published CPU/I/O values are
	// deltas instead of lifetime averages.
	_, _ = s.collector.Collect(ctx)
	warm := s.interval / 2
	if warm > 500*time.Millisecond {
		warm = 500 * time.Millisecond
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(warm):
	}

	// Publish once straight away so the window is not blank for a whole
	// interval (noticeable when MONITOR_REFRESH is 5s or 10s).
	if snap, err := s.collector.Collect(ctx); err == nil {
		publish(snap)
	} else {
		slog.Warn("metrics collection failed", "err", err)
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			snap, err := s.collector.Collect(ctx)
			if err != nil {
				slog.Warn("metrics collection failed", "err", err)
				continue
			}
			publish(snap)
		}
	}
}
