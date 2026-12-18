package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"monitor/internal/metrics"
)

func TestHistoryRing(t *testing.T) {
	h := NewHistory(3)
	assert.False(t, func() bool { _, ok := h.Latest(); return ok }())

	for i := 0; i < 5; i++ {
		h.Add(metrics.Snapshot{Procs: i})
	}
	assert.Equal(t, 3, h.Len())
	all := h.All()
	assert.Equal(t, []int{2, 3, 4}, []int{all[0].Procs, all[1].Procs, all[2].Procs})

	latest, ok := h.Latest()
	assert.True(t, ok)
	assert.Equal(t, 4, latest.Procs)

	// All returns a copy.
	all[0].Procs = 99
	assert.Equal(t, 2, h.All()[0].Procs)
}
