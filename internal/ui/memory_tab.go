package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"monitor/internal/format"
	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

type memoryTab struct {
	root fyne.CanvasObject

	graph *widgets.LineGraph

	total     *summaryKV
	used      *summaryKV
	available *summaryKV
	cached    *summaryKV
	buffers   *summaryKV
	free      *summaryKV
	swap      *summaryKV

	usedBar *summaryBar
	swapBar *summaryBar

	appList *appList
}

func newMemoryTab(icons *widgets.IconCache) *memoryTab {
	p := uitheme.Current()
	t := &memoryTab{graph: widgets.NewLineGraph()}
	t.graph.SetMax(100)

	t.total = newSummaryKV("Total", p.Text)
	t.used = newSummaryKV("Used", p.Purple)
	t.available = newSummaryKV("Available", p.Text)
	t.cached = newSummaryKV("Cached", p.Blue)
	t.buffers = newSummaryKV("Buffers", p.Text)
	t.free = newSummaryKV("Free", p.Text)
	t.swap = newSummaryKV("Swap", p.Text)

	left := summaryLeftColumn(
		t.total, t.used, t.available, t.cached, t.buffers, t.free, t.swap,
	)

	center := summaryChart("MEMORY PRESSURE", legend(
		legendEntry{color: p.Purple, label: "Used"},
		legendEntry{color: p.Blue, label: "Cached"},
	), t.graph)

	t.usedBar = newSummaryBar("Memory used", p.Purple)
	t.swapBar = newSummaryBar("Swap", p.Orange)
	right := summaryRightColumn(t.usedBar, t.swapBar)

	summary := container.NewBorder(nil, nil, left, right, center)
	t.appList = newAppList(modeMemory, icons)
	t.root = container.NewBorder(nil, summaryPanel(summary), nil, nil, t.appList.table)
	return t
}

func (t *memoryTab) Object() fyne.CanvasObject { return t.root }

func (t *memoryTab) Search(q string) { t.appList.SetQuery(q) }

func (t *memoryTab) SelectApp(name string) { t.appList.SelectApp(name) }

func (t *memoryTab) Update(history []metrics.Snapshot, latest metrics.Snapshot) {
	p := uitheme.Current()
	usedValues := make([]float64, 0, len(history))
	cachedValues := make([]float64, 0, len(history))
	for _, s := range history {
		usedValues = append(usedValues, s.Memory.UsedPercent)
		if s.Memory.Total > 0 {
			cachedValues = append(cachedValues, float64(s.Memory.Cached)/float64(s.Memory.Total)*100)
		} else {
			cachedValues = append(cachedValues, 0)
		}
	}
	t.graph.SetSeries(
		widgets.Series{Values: usedValues, Color: p.Purple, Fill: uitheme.Alpha(p.Purple, 38)},
		widgets.Series{Values: cachedValues, Color: p.Blue},
	)

	m := latest.Memory
	t.total.SetValue(format.Bytes(m.Total))
	t.used.SetValue(format.Bytes(m.Used))
	t.available.SetValue(format.Bytes(m.Available))
	t.cached.SetValue(format.Bytes(m.Cached))
	t.buffers.SetValue(format.Bytes(m.Buffers))
	t.free.SetValue(format.Bytes(m.Free))
	if m.SwapTotal == 0 {
		t.swap.SetValue("Disabled")
	} else {
		t.swap.SetValue(format.Bytes(m.SwapUsed) + " / " + format.Bytes(m.SwapTotal))
	}

	t.usedBar.Set("Memory used", format.Bytes(m.Used)+" / "+format.Bytes(m.Total), m.UsedPercent)
	if m.SwapTotal == 0 {
		t.swapBar.Set("Swap", "Disabled", 0)
	} else {
		t.swapBar.Set("Swap", format.Bytes(m.SwapUsed)+" / "+format.Bytes(m.SwapTotal), m.SwapUsedPercent)
	}

	t.appList.Update(latest.Apps)
}
