package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v4/process"
)

// collectProcesses reads every visible process. Unreadable processes (other
// users, exiting PIDs) are skipped silently.
func (c *SystemCollector) collectProcesses(ctx context.Context) ([]ProcRecord, error) {
	pids, err := process.PidsWithContext(ctx)
	if err != nil {
		return nil, err
	}

	records := make([]ProcRecord, 0, len(pids))
	alive := make(map[int32]struct{}, len(pids))

	for _, pid := range pids {
		if err := ctx.Err(); err != nil {
			return records, err
		}
		alive[pid] = struct{}{}

		c.mu.Lock()
		p := c.procCache[pid]
		c.mu.Unlock()
		if p == nil {
			np, err := process.NewProcessWithContext(ctx, pid)
			if err != nil {
				continue
			}
			p = np
			c.mu.Lock()
			c.procCache[pid] = p
			c.mu.Unlock()
		}

		rec := ProcRecord{PID: pid}
		if name, err := p.NameWithContext(ctx); err == nil {
			rec.Name = name
		}
		if exe, err := p.ExeWithContext(ctx); err == nil {
			rec.Exe = exe
		}
		if parent, err := p.ParentWithContext(ctx); err == nil && parent != nil {
			rec.PPID = parent.Pid
		}
		if v, err := p.CPUPercentWithContext(ctx); err == nil {
			rec.CPU = v
		}
		if mi, err := p.MemoryInfoWithContext(ctx); err == nil && mi != nil {
			rec.RSS = mi.RSS
		}
		if t, err := p.NumThreadsWithContext(ctx); err == nil {
			rec.Threads = t
		}
		if io, err := p.IOCountersWithContext(ctx); err == nil && io != nil {
			rec.ReadBytes = io.ReadBytes
			rec.WriteBytes = io.WriteBytes
		}
		if rec.Exe == "" && rec.Name == "" {
			continue
		}
		records = append(records, rec)
	}

	// Forget cached process objects for PIDs that vanished.
	c.mu.Lock()
	for pid := range c.procCache {
		if _, ok := alive[pid]; !ok {
			delete(c.procCache, pid)
		}
	}
	c.mu.Unlock()

	return records, nil
}
