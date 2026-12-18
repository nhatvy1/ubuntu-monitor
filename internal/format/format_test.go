package format

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBytes(t *testing.T) {
	cases := map[uint64]string{
		0:                      "0 B",
		999:                    "999 B",
		1024:                   "1.00 KB",
		1536:                   "1.50 KB",
		10 * 1024 * 1024:       "10.0 MB",
		2 * 1024 * 1024 * 1024: "2.00 GB",
	}
	for in, want := range cases {
		assert.Equal(t, want, Bytes(in), "input %d", in)
	}
}

func TestPercent(t *testing.T) {
	assert.Equal(t, "8.2%", Percent(8.24))
	assert.Equal(t, "100%", Percent(100))
	assert.Equal(t, "0.0%", Percent(-1))
	assert.Equal(t, "12%", Percent0(12.4))
}

func TestCount(t *testing.T) {
	assert.Equal(t, "0", Count(0))
	assert.Equal(t, "999", Count(999))
	assert.Equal(t, "2,184", Count(2184))
	assert.Equal(t, "1,234,567", Count(1234567))
	assert.Equal(t, "-1,000", Count(-1000))
}

func TestRate(t *testing.T) {
	assert.Equal(t, "12.0 MB/s", Rate(12*1024*1024))
	assert.Equal(t, "12M/s", RateCompact(12*1024*1024))
	assert.Equal(t, "0B/s", RateCompact(-5))
}
