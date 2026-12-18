package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"monitor/internal/format"
	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

type diskTab struct {
	root fyne.CanvasObject

	graph *widgets.LineGraph

	read   *summaryKV
	write  *summaryKV
	vols   *summaryKV
	used   *summaryKV
	total  *summaryKV
	volBar [2]*summaryBar

	appList *appList
}

func newDiskTab(icons *widgets.IconCache) *diskTab {
	p := uitheme.Current()
	t := &diskTab{graph: widgets.NewLineGraph()}

	t.read = newSummaryKV("Read", p.Blue)
	t.write = newSummaryKV("Write", p.Orange)
	t.vols = newSummaryKV("Volumes", p.Text)
	t.used = newSummaryKV("Space used", p.Text)
	t.total = newSummaryKV("Total space", p.Text)

	left := summaryLeftColumn(t.read, t.write, t.vols, t.used, t.total)

	center := summaryChart("DISK ACTIVITY", legend(
		legendEntry{color: p.Blue, label: "Read"},
		legendEntry{color: p.Orange, label: "Write"},
	), t.graph)

	t.volBar[0] = newSummaryBar("Storage", p.Storage)
	t.volBar[1] = newSummaryBar("Volume", p.Storage)
	right := summaryRightColumn(t.volBar[0], t.volBar[1])

	summary := container.NewBorder(nil, nil, left, right, center)
	t.appList = newAppList(modeDisk, icons)
	t.root = container.NewBorder(nil, summaryPanel(summary), nil, nil, t.appList.table)
	return t
}

func (t *diskTab) Object() fyne.CanvasObject { return t.root }

func (t *diskTab) Search(q string) { t.appList.SetQuery(q) }

func (t *diskTab) SelectApp(name string) { t.appList.SelectApp(name) }

func (t *diskTab) Update(history []metrics.Snapshot, latest metrics.Snapshot) {
	p := uitheme.Current()
	reads := make([]float64, 0, len(history))
	writes := make([]float64, 0, len(history))
	for _, s := range history {
		reads = append(reads, s.Disk.ReadBps)
		writes = append(writes, s.Disk.WriteBps)
	}
	t.graph.SetSeries(
		widgets.Series{Values: reads, Color: p.Blue},
		widgets.Series{Values: writes, Color: p.Orange},
	)

	d := latest.Disk
	t.read.SetValue(format.Rate(d.ReadBps))
	t.write.SetValue(format.Rate(d.WriteBps))
	t.vols.SetValue(format.Count(len(d.Partitions)))

	var used, total uint64
	for _, part := range d.Partitions {
		used += part.Used
		total += part.Total
	}
	if total > 0 {
		t.used.SetValue(format.Bytes(used))
		t.total.SetValue(format.Bytes(total))
	} else {
		t.used.SetValue("—")
		t.total.SetValue("—")
	}

	vols := topVolumes(d.Partitions, len(t.volBar))
	for i, bar := range t.volBar {
		if i >= len(vols) {
			bar.Set("—", "—", 0)
			bar.value.Text = ""
			bar.value.Refresh()
			continue
		}
		part := vols[i]
		name := strings.TrimSuffix(part.Mountpoint, "/")
		if name == "" {
			name = "/ (System)"
		}
		bar.Set(name, format.Bytes(part.Used)+" / "+format.Bytes(part.Total), part.UsedPercent)
	}

	t.appList.Update(latest.Apps)
}
