package ui

import (
	"image/color"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

var (
	summaryHeight   = uitheme.SummaryHeight
	summaryRowH     = uitheme.SummaryRowHeight
	summaryLeftW    = uitheme.SummaryLeftWidth
	summaryRightW   = uitheme.SummaryRightWidth
	summaryPanelPad = uitheme.SummaryPanelPad
)

// summaryKV is a compact "Label              value" line in the bottom panel.
type summaryKV struct {
	label *canvas.Text
	value *canvas.Text
	obj   fyne.CanvasObject
}

func newSummaryKV(label string, valueColor color.Color) *summaryKV {
	p := uitheme.Current()
	lbl := widgets.Text(label, uitheme.FontSummaryLabel, false, p.Text)
	val := widgets.Mono("—", uitheme.FontSummaryValue, true, valueColor)
	val.Alignment = fyne.TextAlignTrailing
	obj := fixedHeight(summaryRowH, container.NewBorder(
		nil, nil,
		container.New(vCenter{}, lbl),
		nil,
		container.New(vCenter{}, val),
	))
	return &summaryKV{label: lbl, value: val, obj: obj}
}

func (s *summaryKV) SetValue(v string) {
	if s.value.Text == v {
		return
	}
	s.value.Text = v
	s.value.Refresh()
}

func (s *summaryKV) SetColor(c color.Color) {
	s.value.Color = c
	s.value.Refresh()
}

// summaryBar is a label/value row above a rounded meter used in the right side
// of the bottom panel (memory, storage, swap, volumes).
type summaryBar struct {
	label *canvas.Text
	value *canvas.Text
	bar   *widgets.MeterBar
	obj   fyne.CanvasObject
}

func newSummaryBar(label string, fill color.Color) *summaryBar {
	p := uitheme.Current()
	lbl := widgets.Text(label, uitheme.FontSummaryLabel, false, p.Text)
	val := widgets.Mono("—", uitheme.FontSummaryValue, true, p.Text)
	val.Alignment = fyne.TextAlignTrailing
	top := fixedHeight(summaryRowH, container.NewBorder(
		nil, nil,
		container.New(vCenter{}, lbl),
		nil,
		container.New(vCenter{}, val),
	))
	bar := widgets.NewMeterBar(fill)
	bar.SetHeight(6)
	return &summaryBar{
		label: lbl,
		value: val,
		bar:   bar,
		obj:   container.New(&quickVBox{gap: 5}, top, bar),
	}
}

func (b *summaryBar) Set(label, value string, pct float64) {
	if label != "" && b.label.Text != label {
		b.label.Text = label
		b.label.Refresh()
	}
	if b.value.Text != value {
		b.value.Text = value
		b.value.Refresh()
	}
	b.bar.SetValue(pct)
}

// summaryLeftColumn stacks label/value lines at a fixed width with a little
// breathing room before the chart.
func summaryLeftColumn(rows ...*summaryKV) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(rows))
	for i, r := range rows {
		objs[i] = r.obj
	}
	col := container.New(layout.NewCustomPaddedLayout(0, 0, 0, 20), container.New(&quickVBox{gap: 1}, objs...))
	return fixedWidth(summaryLeftW+20, col)
}

// summaryRightColumn vertically centers two meter blocks in the panel.
func summaryRightColumn(bars ...*summaryBar) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(bars))
	for i, b := range bars {
		objs[i] = b.obj
	}
	col := container.New(&quickVBox{gap: 14}, objs...)
	top := float32(39)
	if len(bars) == 1 {
		top = 62
	}
	padded := container.New(layout.NewCustomPaddedLayout(top, 0, 8, 0), col)
	return fixedWidth(summaryRightW+8, padded)
}

// summaryChart wraps a line graph in the white bordered box from the mockup.
func summaryChart(title string, trailing fyne.CanvasObject, graph fyne.CanvasObject) fyne.CanvasObject {
	p := uitheme.Current()
	titleText := widgets.Text(title, uitheme.FontChartTitle, true, p.TextSecondary)
	top := container.NewBorder(
		nil, nil,
		container.New(vCenter{}, titleText),
		trailing,
		nil,
	)

	bg := canvas.NewRectangle(p.Card)
	bg.CornerRadius = 8
	bg.StrokeColor = p.BorderStrong
	bg.StrokeWidth = 1
	box := container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(8, 8, 10, 10), graph))

	return container.NewBorder(
		top, nil, nil, nil,
		container.New(layout.NewCustomPaddedLayout(6, 0, 0, 0), box),
	)
}

// summaryPanel gives every tab the grey overview strip above the footer.
func summaryPanel(content fyne.CanvasObject) fyne.CanvasObject {
	p := uitheme.Current()
	bg := canvas.NewRectangle(p.Panel)
	inner := container.New(
		layout.NewCustomPaddedLayout(16, 16, summaryPanelPad, summaryPanelPad),
		content,
	)
	body := container.NewBorder(widgets.Divider(p.BorderStrong), nil, nil, nil, inner)
	return fixedHeight(summaryHeight, container.NewStack(bg, body))
}

// rootPartition returns the root filesystem, or the largest reported volume
// when the collector did not expose "/".
func rootPartition(parts []metrics.PartitionUsage) (metrics.PartitionUsage, bool) {
	if len(parts) == 0 {
		return metrics.PartitionUsage{}, false
	}
	for _, p := range parts {
		if p.Mountpoint == "/" {
			return p, true
		}
	}
	best := parts[0]
	for _, p := range parts[1:] {
		if p.Total > best.Total {
			best = p
		}
	}
	return best, true
}

// topVolumes returns up to n volumes ordered by total capacity (largest first).
func topVolumes(parts []metrics.PartitionUsage, n int) []metrics.PartitionUsage {
	out := append([]metrics.PartitionUsage(nil), parts...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Total > out[j].Total })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
