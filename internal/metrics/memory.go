package metrics

import (
	"context"

	"github.com/shirou/gopsutil/v4/mem"
)

func (c *SystemCollector) collectMemory(ctx context.Context, out *MemStats) {
	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil || vm == nil {
		return
	}
	out.Total = vm.Total
	out.Available = vm.Available
	out.Free = vm.Free
	out.Cached = vm.Cached + vm.Sreclaimable
	out.Buffers = vm.Buffers

	// Linux "used" is best expressed as Total - Available.
	if vm.Total >= vm.Available {
		out.Used = vm.Total - vm.Available
	} else {
		out.Used = vm.Used
	}
	if vm.Total > 0 {
		out.UsedPercent = float64(out.Used) / float64(vm.Total) * 100
	}

	swap, err := mem.SwapMemoryWithContext(ctx)
	if err == nil && swap != nil {
		out.SwapTotal = swap.Total
		out.SwapUsed = swap.Used
		out.SwapFree = swap.Free
		out.SwapUsedPercent = swap.UsedPercent
	}
}
