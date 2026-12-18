package ui

import (
	"fmt"
	"image/color"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"monitor/internal/format"
	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

var (
	// quickWidth/quickHeight size the borderless tray quick-view panel.
	quickWidth  = uitheme.QuickWidth
	quickHeight = uitheme.QuickHeight

	quickPad     float32 = 12 // outer window padding
	quickCardPad float32 = 12 // card inner padding

	quickRowHeight         = uitheme.QuickRowHeight
	quickRowPad    float32 = 6
	quickIconSize          = uitheme.QuickIconSize
	quickIconGap   float32 = 8
	quickColGap    float32 = 8
	quickCPUWidth          = uitheme.QuickCPUColumnW
	quickMemWidth          = uitheme.QuickMemColumnW
)

const quickMaxApps = 5

// QuickViewCallbacks are invoked from the tray quick-view panel.
type QuickViewCallbacks struct {
	OpenApp func(name string)
	Open    func()
	Quit    func()
}

// QuickView is the compact panel shown when the tray icon is left-clicked.
// It replaces the old long native tray menu with a readable overview and a
// single top-applications list.
type QuickView struct {
	win   fyne.Window
	cb    QuickViewCallbacks
	icons *widgets.IconCache
	root  fyne.CanvasObject

	cpuBar  *widgets.MeterBar
	memBar  *widgets.MeterBar
	cpuVal  *canvas.Text
	memVal  *canvas.Text
	diskVal *canvas.Text
	rows    []*quickAppRow
}

// NewQuickView creates the borderless panel on desktop drivers. It returns
// nil when the driver does not support splash windows.
func NewQuickView(a fyne.App, cb QuickViewCallbacks) *QuickView {
	drv, ok := a.Driver().(desktop.Driver)
	if !ok {
		return nil
	}
	w := drv.CreateSplashWindow()
	q := newQuickView(w, cb)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(quickWidth, quickHeight))
	w.SetFixedSize(true)
	w.CenterOnScreen()
	return q
}

func newQuickView(w fyne.Window, cb QuickViewCallbacks) *QuickView {
	q := &QuickView{
		win:   w,
		cb:    cb,
		icons: widgets.NewIconCache(),
	}
	q.build()
	w.SetContent(q.root)
	w.SetCloseIntercept(func() { w.Hide() })
	w.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyEscape}, func(fyne.Shortcut) {
		w.Hide()
	})
	return q
}

// Window exposes the underlying panel window for the system tray.
func (q *QuickView) Window() fyne.Window { return q.win }

// Update refreshes the overview meters and top-app list in place.
func (q *QuickView) Update(snap metrics.Snapshot) {
	if q == nil {
		return
	}
	q.cpuBar.SetValue(snap.CPU.Total)
	setCanvasText(q.cpuVal, format.Percent0(snap.CPU.Total))

	q.memBar.SetValue(snap.Memory.UsedPercent)
	setCanvasText(q.memVal, format.Bytes(snap.Memory.Used)+" / "+format.Bytes(snap.Memory.Total))

	setCanvasText(q.diskVal, fmt.Sprintf("R %s  ·  W %s",
		format.RateCompact(snap.Disk.ReadBps), format.RateCompact(snap.Disk.WriteBps)))

	top := quickTopApps(snap.Apps)
	for i, row := range q.rows {
		if i < len(top) {
			row.SetData(top[i])
		} else {
			row.Clear()
		}
	}
}

func setCanvasText(t *canvas.Text, s string) {
	if t.Text == s {
		return
	}
	t.Text = s
	t.Refresh()
}

// quickTopApps returns up to quickMaxApps applications ordered by CPU usage.
func quickTopApps(apps []metrics.AppUsage) []metrics.AppUsage {
	out := make([]metrics.AppUsage, 0, len(apps))
	for _, a := range apps {
		if a.CPU <= 0.05 {
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CPU == out[j].CPU {
			return out[i].RSS > out[j].RSS
		}
		return out[i].CPU > out[j].CPU
	})
	if len(out) > quickMaxApps {
		out = out[:quickMaxApps]
	}
	return out
}

func (q *QuickView) build() {
	p := uitheme.Current()

	// Header: brand mark + title.
	header := container.NewBorder(
		nil, nil,
		container.NewHBox(
			container.NewGridWrap(fyne.NewSize(22, 22), appMark(p)),
			gapH(4),
			widgets.Text("Activity Monitor", uitheme.FontQuickTitle, true, p.Text),
		),
		nil, nil,
	)

	// Overview card: CPU / Memory meters and disk throughput.
	q.cpuBar = widgets.NewMeterBar(p.Blue)
	q.cpuBar.SetHeight(6)
	q.memBar = widgets.NewMeterBar(p.Purple)
	q.memBar.SetHeight(6)

	q.cpuVal = quickValueText(p.Text)
	q.memVal = quickValueText(p.Text)
	q.diskVal = quickValueText(p.Text)

	overview := quickCard(container.New(&quickVBox{gap: 4},
		quickMeterRow("CPU", q.cpuBar, q.cpuVal, 68),
		quickMeterRow("Memory", q.memBar, q.memVal, 148),
		quickKeyValueRow("Disk", q.diskVal),
	))

	// Top applications card: table-style header + hoverable rows.
	title := widgets.Text("Top Applications", uitheme.FontQuickHeading, true, p.Text)
	titleRow := fixedHeight(22, container.New(vCenter{}, title))

	nameCap := quickColumnCaption("Application", p.TextSecondary, fyne.TextAlignLeading)
	cpuCap := quickColumnCaption("% CPU", p.TextSecondary, fyne.TextAlignTrailing)
	memCap := quickColumnCaption("Memory", p.TextSecondary, fyne.TextAlignTrailing)
	colHeader := fixedHeight(16, container.New(&quickColumnsLayout{}, nameCap, cpuCap, memCap))

	appsBody := container.New(&quickVBox{gap: 0},
		titleRow,
		gap(4),
		colHeader,
		gap(2),
	)
	for i := 0; i < quickMaxApps; i++ {
		row := newQuickAppRow(q.icons, func(name string) {
			if q.cb.OpenApp != nil {
				q.cb.OpenApp(name)
			}
			if q.win != nil {
				q.win.Hide()
			}
		})
		q.rows = append(q.rows, row)
		appsBody.Add(row)
	}
	appsCard := quickCard(appsBody)

	open := widget.NewButton("Open Monitor", func() {
		if q.cb.Open != nil {
			q.cb.Open()
		}
		if q.win != nil {
			q.win.Hide()
		}
	})
	open.Importance = widget.HighImportance
	quit := widget.NewButton("Quit", func() {
		if q.cb.Quit != nil {
			q.cb.Quit()
		}
	})
	quit.Importance = widget.LowImportance
	footer := container.NewGridWithColumns(2, open, quit)

	inner := container.NewBorder(
		fixedHeight(24, container.New(vCenter{}, header)),
		footer,
		nil, nil,
		container.New(&quickVBox{gap: 10}, overview, appsCard),
	)
	padded := container.New(layout.NewCustomPaddedLayout(quickPad, quickPad, quickPad, quickPad), inner)
	q.root = container.NewStack(canvas.NewRectangle(p.Window), padded)
}

func quickCard(body fyne.CanvasObject) fyne.CanvasObject {
	p := uitheme.Current()
	bg := canvas.NewRectangle(p.Card)
	bg.CornerRadius = 12
	bg.StrokeColor = p.Border
	bg.StrokeWidth = 1
	bg.Shadow = canvas.Shadow{
		Color:      uitheme.Alpha(color.Black, 16),
		BlurRadius: 10,
		Offset:     fyne.NewPos(0, 2),
		Variant:    canvas.BoxShadow,
	}
	padded := container.New(layout.NewCustomPaddedLayout(quickCardPad, quickCardPad, quickCardPad, quickCardPad), body)
	return container.NewStack(bg, padded)
}

func quickLabel(s string, p uitheme.Palette) *canvas.Text {
	t := canvas.NewText(s, p.Text)
	t.TextSize = uitheme.FontQuickLabel
	t.FontSource = uitheme.InterMedium()
	return t
}

func quickValueText(col color.Color) *canvas.Text {
	t := canvas.NewText("—", col)
	t.TextSize = uitheme.FontQuickValue
	t.FontSource = uitheme.InterSemiBold()
	t.Alignment = fyne.TextAlignTrailing
	return t
}

func quickColumnCaption(s string, col color.Color, align fyne.TextAlign) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = uitheme.FontQuickCaption
	t.FontSource = uitheme.InterMedium()
	t.Alignment = align
	return t
}

// quickMeterRow lays out a label, an expanding meter and a right-aligned value.
func quickMeterRow(label string, bar *widgets.MeterBar, value *canvas.Text, valueW float32) fyne.CanvasObject {
	p := uitheme.Current()
	lbl := quickLabel(label, p)
	left := fixedWidth(58, container.New(vCenter{}, lbl))
	right := fixedWidth(valueW, container.New(vCenter{}, value))
	center := container.New(layout.NewCustomPaddedLayout(0, 0, 8, 8), bar)
	return fixedHeight(24, container.NewBorder(nil, nil, left, right, center))
}

// quickKeyValueRow lays out a label and a right-aligned value without a meter.
func quickKeyValueRow(label string, value *canvas.Text) fyne.CanvasObject {
	p := uitheme.Current()
	lbl := quickLabel(label, p)
	left := fixedWidth(58, container.New(vCenter{}, lbl))
	return fixedHeight(24, container.NewBorder(nil, nil, left, nil, container.New(vCenter{}, value)))
}

// quickVBox stacks children at their minimum height, top-aligned.
type quickVBox struct{ gap float32 }

func (l *quickVBox) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for i, o := range objs {
		s := o.MinSize()
		if s.Width > w {
			w = s.Width
		}
		if i > 0 {
			h += l.gap
		}
		h += s.Height
	}
	return fyne.NewSize(w, h)
}

func (l *quickVBox) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	for _, o := range objs {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h + l.gap
	}
}

// vCenter vertically centers a single child inside the available height.
type vCenter struct{}

func (vCenter) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	return objs[0].MinSize()
}

func (vCenter) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	h := objs[0].MinSize().Height
	if h > size.Height {
		h = size.Height
	}
	objs[0].Move(fyne.NewPos(0, (size.Height-h)/2))
	objs[0].Resize(fyne.NewSize(size.Width, h))
}

// quickColumnGeometry shares the column positions between the caption header
// and the application rows.
func quickColumnGeometry(width float32) (nameX, nameW, cpuX, memX float32) {
	memX = width - quickRowPad - quickMemWidth
	cpuX = memX - quickColGap - quickCPUWidth
	nameX = quickRowPad + quickIconSize + quickIconGap
	nameW = cpuX - quickColGap - nameX
	if nameW < 0 {
		nameW = 0
	}
	return
}

type quickColumnsLayout struct{}

func (quickColumnsLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(200, 16)
}

func (quickColumnsLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 3 {
		return
	}
	_, _, cpuX, memX := quickColumnGeometry(size.Width)
	h := float32(14)
	objs[0].Move(fyne.NewPos(quickRowPad, (size.Height-h)/2))
	objs[0].Resize(fyne.NewSize(cpuX-quickColGap-quickRowPad, h))
	objs[1].Move(fyne.NewPos(cpuX, (size.Height-h)/2))
	objs[1].Resize(fyne.NewSize(quickCPUWidth, h))
	objs[2].Move(fyne.NewPos(memX, (size.Height-h)/2))
	objs[2].Resize(fyne.NewSize(quickMemWidth, h))
}

// quickAppRow is one clickable application line in the quick view.
type quickAppRow struct {
	widget.BaseWidget

	icons  *widgets.IconCache
	onTap  func(name string)
	name   string
	cpu    string
	mem    string
	icon   string
	active bool

	hovered  bool
	renderer *quickAppRowRenderer
}

func newQuickAppRow(icons *widgets.IconCache, onTap func(name string)) *quickAppRow {
	r := &quickAppRow{icons: icons, onTap: onTap}
	r.ExtendBaseWidget(r)
	return r
}

func (r *quickAppRow) MinSize() fyne.Size { return fyne.NewSize(0, quickRowHeight) }

// SetData fills the row from an application usage record.
func (r *quickAppRow) SetData(a metrics.AppUsage) {
	r.name = a.Name
	r.cpu = format.Percent(a.CPU)
	r.mem = format.Bytes(a.RSS)
	r.icon = a.IconPath
	r.active = true
	r.sync()
}

// Clear empties the row; unused slots keep the card height stable.
func (r *quickAppRow) Clear() {
	r.name, r.cpu, r.mem, r.icon = "", "", "", ""
	r.active = false
	r.hovered = false
	r.sync()
}

func (r *quickAppRow) sync() {
	if r.renderer != nil {
		r.renderer.syncData()
	}
	r.Refresh()
}

func (r *quickAppRow) Tapped(*fyne.PointEvent) {
	if !r.active || r.onTap == nil {
		return
	}
	r.onTap(r.name)
}

func (r *quickAppRow) MouseIn(*fyne.PointEvent) {
	r.hovered = true
	if r.renderer != nil {
		r.renderer.applyColors()
	}
}

func (r *quickAppRow) MouseOut() {
	r.hovered = false
	if r.renderer != nil {
		r.renderer.applyColors()
	}
}

func (r *quickAppRow) Cursor() desktop.Cursor {
	if r.active {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

func (r *quickAppRow) CreateRenderer() fyne.WidgetRenderer {
	r.renderer = &quickAppRowRenderer{row: r}
	r.renderer.build()
	return r.renderer
}

type quickAppRowRenderer struct {
	row *quickAppRow

	bg      *canvas.Rectangle
	iconBox *fyne.Container
	name    *canvas.Text
	cpu     *canvas.Text
	mem     *canvas.Text

	iconPath string
	iconName string
	lastName string
	lastW    float32
}

func (r *quickAppRowRenderer) build() {
	p := uitheme.Current()
	r.bg = canvas.NewRectangle(color.Transparent)
	r.bg.CornerRadius = 6

	r.iconBox = container.NewStack()

	r.name = canvas.NewText("", p.Text)
	r.name.TextSize = uitheme.FontQuickName
	r.name.FontSource = uitheme.InterMedium()

	r.cpu = canvas.NewText("", p.Text)
	r.cpu.TextSize = uitheme.FontQuickNumber
	r.cpu.TextStyle = fyne.TextStyle{Monospace: true}
	r.cpu.Alignment = fyne.TextAlignTrailing

	r.mem = canvas.NewText("", p.Text)
	r.mem.TextSize = uitheme.FontQuickNumber
	r.mem.TextStyle = fyne.TextStyle{Monospace: true}
	r.mem.Alignment = fyne.TextAlignTrailing

	r.syncData()
}

func (r *quickAppRowRenderer) syncData() {
	r.name.Text = r.row.name
	r.cpu.Text = r.row.cpu
	r.mem.Text = r.row.mem
	if r.row.name == "" {
		r.iconBox.RemoveAll()
		r.iconPath, r.iconName = "", ""
	} else if r.row.icon != r.iconPath || r.row.name != r.iconName {
		r.iconBox.RemoveAll()
		r.iconBox.Add(r.row.icons.Icon(r.row.name, r.row.icon))
		r.iconPath, r.iconName = r.row.icon, r.row.name
	}
	r.lastName = ""
	r.name.Refresh()
	r.cpu.Refresh()
	r.mem.Refresh()
	r.Layout(r.row.Size())
}

func (r *quickAppRowRenderer) applyColors() {
	p := uitheme.Current()
	if r.row.hovered && r.row.active {
		r.bg.FillColor = p.HoverRow
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
}

func (r *quickAppRowRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	nameX, nameW, cpuX, memX := quickColumnGeometry(size.Width)

	iconY := (size.Height - quickIconSize) / 2
	r.iconBox.Move(fyne.NewPos(quickRowPad, iconY))
	r.iconBox.Resize(fyne.NewSize(quickIconSize, quickIconSize))

	if nameW != r.lastW || r.row.name != r.lastName {
		r.name.Text = widgets.Truncate(r.row.name, nameW, 14, fyne.TextStyle{}, uitheme.InterMedium())
		r.name.Refresh()
		r.lastW = nameW
		r.lastName = r.row.name
	}
	textY := (size.Height - 20) / 2
	r.name.Move(fyne.NewPos(nameX, textY))
	r.name.Resize(fyne.NewSize(nameW, 20))
	r.cpu.Move(fyne.NewPos(cpuX, textY))
	r.cpu.Resize(fyne.NewSize(quickCPUWidth, 20))
	r.mem.Move(fyne.NewPos(memX, textY))
	r.mem.Resize(fyne.NewSize(quickMemWidth, 20))
}

func (r *quickAppRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, quickRowHeight)
}

func (r *quickAppRowRenderer) Refresh() {
	r.applyColors()
	r.Layout(r.row.Size())
}

func (r *quickAppRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.iconBox, r.name, r.cpu, r.mem}
}

func (r *quickAppRowRenderer) Destroy() {}
