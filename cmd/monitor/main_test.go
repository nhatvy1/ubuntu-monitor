package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRefreshInterval(t *testing.T) {
	cases := []struct {
		env  string
		want time.Duration
	}{
		{"", time.Second},
		{"2s", 2 * time.Second},
		{"250ms", 250 * time.Millisecond},
		{"10s", 10 * time.Second},
		{"10ms", time.Second}, // too fast
		{"1m", time.Second},   // too slow
		{"nonsense", time.Second},
	}
	for _, tc := range cases {
		t.Setenv("MONITOR_REFRESH", tc.env)
		assert.Equal(t, tc.want, refreshInterval(), "MONITOR_REFRESH=%q", tc.env)
	}
}

func TestHistorySamplesKeepsOneMinute(t *testing.T) {
	assert.Equal(t, 60, historySamples(time.Second))
	assert.Equal(t, 30, historySamples(2*time.Second))
	assert.Equal(t, 6, historySamples(10*time.Second))
	assert.Equal(t, 240, historySamples(250*time.Millisecond))
	assert.GreaterOrEqual(t, historySamples(time.Hour), 4)
}
