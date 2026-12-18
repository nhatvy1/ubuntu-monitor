package metrics

import (
	"context"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// Collector produces a Snapshot. Both the main window and the tray consume the
// same snapshots.
type Collector interface {
	Collect(ctx context.Context) (Snapshot, error)
}

// SystemCollector reads CPU, memory, disk and per-application usage.
type SystemCollector struct {
	grouper *Grouper

	mu        sync.Mutex
	procCache map[int32]*process.Process

	procEvery  time.Duration
	lastProc   time.Time
	haveProcs  bool
	cachedApps []AppUsage
	summary    GroupSummary

	haveCPUPrev bool
	cpuPrev     cpuTimes

	haveDiskPrev bool
	diskPrev     diskIO
	diskPrevTime time.Time
}

// NewSystemCollector builds a collector with the desktop entry resolver.
func NewSystemCollector() *SystemCollector {
	return newSystemCollector(LoadDesktopEntries())
}

func newSystemCollector(resolver Resolver) *SystemCollector {
	return &SystemCollector{
		grouper:   NewGrouper(resolver),
		procCache: map[int32]*process.Process{},
		procEvery: 2 * time.Second,
	}
}

// SetProcessInterval controls how often the (comparatively expensive) process
// scan runs. The system counters are always sampled on every Collect call.
func (c *SystemCollector) SetProcessInterval(d time.Duration) {
	if d <= 0 {
		return
	}
	c.mu.Lock()
	c.procEvery = d
	c.mu.Unlock()
}

// Collect gathers one snapshot. Errors from individual subsystems are ignored
// so that a single failing source never blanks the whole UI.
func (c *SystemCollector) Collect(ctx context.Context) (Snapshot, error) {
	now := time.Now()
	snap := Snapshot{Time: now}

	c.collectCPU(ctx, &snap.CPU)
	c.collectMemory(ctx, &snap.Memory)
	c.collectDisk(ctx, &snap.Disk, now)

	needProcs := true
	c.mu.Lock()
	if c.haveProcs && now.Sub(c.lastProc) < c.procEvery {
		needProcs = false
	}
	c.mu.Unlock()

	if needProcs {
		records, err := c.collectProcesses(ctx)
		if err == nil {
			apps, summary := c.grouper.Group(records, now)
			c.mu.Lock()
			c.cachedApps = apps
			c.summary = summary
			c.lastProc = now
			c.haveProcs = true
			c.mu.Unlock()
		}
	}

	c.mu.Lock()
	snap.Apps = c.cachedApps
	snap.Procs = c.summary.Procs
	snap.Threads = c.summary.Threads
	c.mu.Unlock()

	snap.CPU.Procs = snap.Procs
	snap.CPU.Threads = snap.Threads
	return snap, nil
}
