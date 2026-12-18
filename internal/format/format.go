// Package format provides human readable rendering of metric values.
package format

import (
	"fmt"
	"math"
	"strings"
)

// Bytes renders a byte count using binary units, e.g. "2.4 GB".
func Bytes(v uint64) string {
	const unit = 1024
	if v < unit {
		return fmt.Sprintf("%d B", v)
	}
	div, exp := uint64(unit), 0
	for n := v / unit; n >= unit && exp < 4; n /= unit {
		div *= unit
		exp++
	}
	value := float64(v) / float64(div)
	suffix := "KMGTPE"[exp]
	if value >= 100 {
		return fmt.Sprintf("%.0f %cB", value, suffix)
	}
	if value >= 10 {
		return fmt.Sprintf("%.1f %cB", value, suffix)
	}
	return fmt.Sprintf("%.2f %cB", value, suffix)
}

// Rate renders bytes per second, e.g. "12.4 MB/s".
func Rate(v float64) string {
	if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	return Bytes(uint64(v)) + "/s"
}

// RateCompact is used in tight spaces (tray): "12M/s".
func RateCompact(v float64) string {
	if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	switch {
	case v >= 1024*1024*1024:
		return fmt.Sprintf("%.1fG/s", v/(1024*1024*1024))
	case v >= 1024*1024:
		return fmt.Sprintf("%.0fM/s", v/(1024*1024))
	case v >= 1024:
		return fmt.Sprintf("%.0fK/s", v/1024)
	}
	return fmt.Sprintf("%.0fB/s", v)
}

// Percent renders a percentage with one decimal, e.g. "8.2%".
func Percent(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f%%", v)
	}
	return fmt.Sprintf("%.1f%%", v)
}

// Percent0 renders a percentage with no decimals.
func Percent0(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		v = 0
	}
	return fmt.Sprintf("%.0f%%", v)
}

// Count adds thousands separators: 2184 -> "2,184".
func Count(v int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Load renders a load average with two decimals.
func Load(v float64) string {
	return fmt.Sprintf("%.2f", v)
}
