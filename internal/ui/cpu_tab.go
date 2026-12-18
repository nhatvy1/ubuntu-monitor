package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"monitor/internal/format"
	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

type cpuTab struct {
	root fyne.CanvasObject

	graph *widgets.LineGraph

	system  *summaryKV
	user    *summaryKV
	idle    *summaryKV
	threads *summaryKV
	procs   *summaryKV
	load    *summaryKV
	cores   *summaryKV

	memBar     *summaryBar
	storageBar *summaryBar

	appList *appList
}

func newCPUTab(icons *widgets.IconCache) *cpuTab {
	p := uitheme.Current()
	t := &cpuTab{graph: widgets.NewLineGraph()}
	t.graph.SetMax(100)

	t.system = newSummaryKV("System", p.Red)
	t.user = newSummaryKV("User", p.Blue)
	t.idle = newSummaryKV("Idle", p.Text)
	t.threads = newSummaryKV("Threads", p.Text)
	t.procs = newSummaryKV("Processes", p.Text)
	t.load = newSummaryKV("Load avg", p.TextSecondary)
	t.cores = newSummaryKV("Cores", p.Text)

	left := summaryLeftColumn(
		t.system, t.user, t.idle, t.threads, t.procs, t.load, t.cores,
	)

	center := summaryChart("CPU LOAD", legend(
		legendEntry{color: p.Blue, label: "User + System"},
		legendEntry{color: p.Red, label: "System"},
	), t.graph)

	t.memBar = newSummaryBar("Memory used", p.Purple)
	t.storageBar = newSummaryBar("Storage", p.Storage)
	right := summaryRightColumn(t.memBar, t.storageBar)

	summary := container.NewBorder(nil, nil, left, right, center)
	t.appList = newAppList(modeCPU, icons)
	t.root = container.NewBorder(nil, summaryPanel(summary), nil, nil, t.appList.table)
	return t
}

func (t *cpuTab) Object() fyne.CanvasObject { return t.root }

func (t *cpuTab) Search(q string) { t.appList.SetQuery(q) }

func (t *cpuTab) SelectApp(name string) { t.appList.SelectApp(name) }

func (t *cpuTab) Update(history []metrics.Snapshot, latest metrics.Snapshot) {
	p := uitheme.Current()

	total := make([]float64, 0, len(history))
	system := make([]float64, 0, len(history))
	for _, s := range history {
		total = append(total, s.CPU.Total)
		system = append(system, s.CPU.System)
	}
	t.graph.SetSeries(
		widgets.Series{Values: total, Color: p.Blue, Fill: uitheme.Alpha(p.Blue, 38)},
		widgets.Series{Values: system, Color: p.Red},
	)

	c := latest.CPU
	t.system.SetValue(format.Percent(c.System))
	t.user.SetValue(format.Percent(c.User))
	t.idle.SetValue(format.Percent(c.Idle))
	t.threads.SetValue(format.Count(latest.Threads))
	t.procs.SetValue(format.Count(latest.Procs))
	t.load.SetValue(format.Load(c.Load1) + " / " + format.Load(c.Load5) + " / " + format.Load(c.Load15))
	nCores := c.NumCores
	if nCores == 0 {
		nCores = len(c.Cores)
	}
	t.cores.SetValue(format.Count(nCores))

	m := latest.Memory
	t.memBar.Set("Memory used", format.Bytes(m.Used)+" / "+format.Bytes(m.Total), m.UsedPercent)

	if part, ok := rootPartition(latest.Disk.Partitions); ok {
		t.storageBar.Set("Storage", format.Bytes(part.Used)+" / "+format.Bytes(part.Total), part.UsedPercent)
	} else {
		t.storageBar.Set("Storage", "—", 0)
	}

	t.appList.Update(latest.Apps)
}
