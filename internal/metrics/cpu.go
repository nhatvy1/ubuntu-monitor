package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
)

type cpuTimes struct {
	user, system, idle, nice, iowait, irq, softirq, steal float64
}

func (c *SystemCollector) collectCPU(ctx context.Context, out *CPUStats) {
	cores, err := cpu.PercentWithContext(ctx, 0, true)
	if err == nil {
		out.Cores = cores
		out.NumCores = len(cores)
	}

	times, err := cpu.TimesWithContext(ctx, false)
	if err == nil && len(times) > 0 {
		t := times[0]
		cur := cpuTimes{
			user: t.User, system: t.System, idle: t.Idle, nice: t.Nice,
			iowait: t.Iowait, irq: t.Irq, softirq: t.Softirq, steal: t.Steal,
		}
		if c.haveCPUPrev {
			if d, ok := cpuDelta(cur, c.cpuPrev); ok {
				out.User, out.System, out.Idle, out.Total = d.user, d.system, d.idle, d.total
			}
		}
		c.cpuPrev = cur
		c.haveCPUPrev = true
	}

	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		out.Load1, out.Load5, out.Load15 = avg.Load1, avg.Load5, avg.Load15
	}

	if len(out.Cores) == 0 {
		// Keep a stable width for the cores card if the first read failed.
		if n, err := cpu.CountsWithContext(ctx, true); err == nil {
			out.Cores = make([]float64, n)
			out.NumCores = n
		}
	}
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

type cpuSplit struct {
	user, system, idle, total float64
}

// cpuDelta turns two cumulative /proc/stat samples into percentages. The
// second return value is false when no CPU time elapsed (or the counters
// went backwards because of a suspend/resume).
func cpuDelta(cur, prev cpuTimes) (cpuSplit, bool) {
	user := (cur.user - prev.user) + (cur.nice - prev.nice)
	system := (cur.system - prev.system) + (cur.irq - prev.irq) +
		(cur.softirq - prev.softirq) + (cur.steal - prev.steal)
	idle := (cur.idle - prev.idle) + (cur.iowait - prev.iowait)
	total := user + system + idle
	if total <= 0 {
		return cpuSplit{}, false
	}
	split := cpuSplit{
		user:   clampPct(user / total * 100),
		system: clampPct(system / total * 100),
		idle:   clampPct(idle / total * 100),
	}
	split.total = clampPct(split.user + split.system)
	return split, true
}
