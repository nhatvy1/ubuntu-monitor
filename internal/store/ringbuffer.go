// Package store keeps a short in-memory history of snapshots for the charts.
package store

import (
	"sync"

	"monitor/internal/metrics"
)

// History is a fixed-size ring buffer of snapshots.
type History struct {
	mu   sync.RWMutex
	max  int
	data []metrics.Snapshot
}

// NewHistory creates a history holding at most max snapshots.
func NewHistory(max int) *History {
	if max <= 0 {
		max = 1
	}
	return &History{max: max, data: make([]metrics.Snapshot, 0, max)}
}

// Add appends a snapshot, dropping the oldest one when full.
func (h *History) Add(s metrics.Snapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.data) == h.max {
		copy(h.data, h.data[1:])
		h.data[len(h.data)-1] = s
		return
	}
	h.data = append(h.data, s)
}

// Latest returns the newest snapshot.
func (h *History) Latest() (metrics.Snapshot, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.data) == 0 {
		return metrics.Snapshot{}, false
	}
	return h.data[len(h.data)-1], true
}

// All returns a copy of the buffered snapshots, oldest first.
func (h *History) All() []metrics.Snapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]metrics.Snapshot, len(h.data))
	copy(out, h.data)
	return out
}

// Len returns the number of buffered snapshots.
func (h *History) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.data)
}
