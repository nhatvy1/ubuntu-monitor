package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uitheme "monitor/internal/ui/theme"
)

// Column describes one column of the application table. A zero Width means
// the column takes the remaining horizontal space.
type Column struct {
	Title string
	Width float32
	Align fyne.TextAlign
}

// TableRow is one display row: an application name, optional icon and the
// pre-formatted cell values (one per non-name column).
type TableRow struct {
	Name     string
	IconPath string
	Values   []string
}

var (
	tableRowHeight    = uitheme.TableRowHeight
	tableHeaderHeight = uitheme.TableHeaderHeight
	tableIconSize     = uitheme.TableIconSize
	tableHPad         = uitheme.TableHPad
	tableColGap       = uitheme.TableColGap
)

// AppTable is a lightweight, sortable, hoverable application table.
type AppTable struct {
	widget.BaseWidget

	columns  []Column
	rows     []TableRow
	selected int
	sortCol  int
	sortAsc  bool

	icons *IconCache

	onSelect func(int, TableRow)
	onSort   func(int)

	header    *tableHeader
	body      *fyne.Container
	scroll    *container.Scroll
	empty     *canvas.Text
	emptyWrap *fyne.Container
	rowPool   []*appRow
}

// NewAppTable creates an empty table. sortCol = -1 means no active sort.
func NewAppTable(icons *IconCache, columns []Column, onSelect func(int, TableRow), onSort func(int)) *AppTable {
	t := &AppTable{
		columns:  columns,
		icons:    icons,
		selected: -1,
		sortCol:  1,
		onSelect: onSelect,
		onSort:   onSort,
	}
	t.ExtendBaseWidget(t)
	return t
}

// SetSort updates the arrow shown in the header.
func (t *AppTable) SetSort(col int, asc bool) {
	t.sortCol, t.sortAsc = col, asc
	if t.header != nil {
		t.header.Refresh()
	}
}

// SetSelected highlights a row (-1 clears the selection).
func (t *AppTable) SetSelected(i int) {
	if i >= len(t.rows) {
		i = -1
	}
	if t.selected == i {
		return
	}
	t.selected = i
	for idx, r := range t.rowPool {
		r.SetSelected(idx == i && idx < len(t.rows))
	}
}

// Selected returns the selected row index or -1.
func (t *AppTable) Selected() int { return t.selected }

// SetRows replaces the displayed data.
func (t *AppTable) SetRows(rows []TableRow) {
	t.rows = rows
	if t.selected >= len(rows) {
		t.selected = -1
	}
	t.populate()
}

// populate syncs the row pool and the scroll body with t.rows. It is safe to
// call before the widget has been rendered (in which case it is a no-op).
func (t *AppTable) populate() {
	for len(t.rowPool) < len(t.rows) {
		t.rowPool = append(t.rowPool, newAppRow(t))
	}
	for i := range t.rows {
		t.rowPool[i].SetData(i, t.rows[i])
		t.rowPool[i].SetSelected(i == t.selected)
	}
	if t.body == nil {
		return
	}
	t.body.RemoveAll()
	for i := range t.rows {
		t.body.Add(t.rowPool[i])
	}
	if len(t.rows) == 0 {
		t.emptyWrap.Show()
	} else {
		t.emptyWrap.Hide()
	}
	t.body.Refresh()
}

// MinSize gives the table a usable minimum height.
func (t *AppTable) MinSize() fyne.Size {
	return fyne.NewSize(320, 120)
}

func (t *AppTable) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()
	t.header = &tableHeader{table: t}
	t.header.ExtendBaseWidget(t.header)

	t.body = container.NewVBox()
	t.scroll = container.NewVScroll(t.body)

	t.empty = Caption("No applications to show", p.TextSecondary)
	t.empty.Alignment = fyne.TextAlignCenter
	t.emptyWrap = container.NewCenter(t.empty)
	t.emptyWrap.Hide()

	t.populate()

	stack := container.NewStack(t.scroll, t.emptyWrap)
	return widget.NewSimpleRenderer(container.NewBorder(t.header, nil, nil, nil, stack))
}

func (t *AppTable) headerLabel(col int) string {
	title := t.columns[col].Title
	if col == t.sortCol {
		if t.sortAsc {
			return title + "  ▲"
		}
		return title + "  ▼"
	}
	return title
}

// columnGeometry positions value cells from the right edge.
func columnGeometry(cols []Column, width float32) (xs []float32, ws []float32, nameX, nameW float32) {
	n := len(cols)
	xs = make([]float32, n)
	ws = make([]float32, n)
	x := width - tableHPad
	for i := n - 1; i >= 1; i-- {
		w := cols[i].Width
		if w <= 0 {
			w = 60
		}
		x -= w
		xs[i] = x
		ws[i] = w
		x -= tableColGap
	}
	nameX = tableHPad + tableIconSize + 8
	nameW = x - nameX
	if nameW < 0 {
		nameW = 0
	}
	return
}

// appRow is a single row widget.
type appRow struct {
	widget.BaseWidget

	table    *AppTable
	index    int
	data     TableRow
	selected bool
	hovered  bool

	renderer *appRowRenderer
}

func newAppRow(t *AppTable) *appRow {

	r := &appRow{table: t}
	r.ExtendBaseWidget(r)
	return r
}

// SetData updates the row contents in place.
func (r *appRow) SetData(i int, data TableRow) {
	r.index = i
	r.data = data
	if r.renderer == nil {
		return
	}
	for j, v := range data.Values {
		if j+1 < len(r.renderer.values) && r.renderer.values[j+1] != nil {
			r.renderer.values[j+1].Text = v
			r.renderer.values[j+1].Refresh()
		}
	}
	if r.renderer.iconPath != data.IconPath || r.renderer.iconName != data.Name {
		r.renderer.setIcon(r.table.icons.Icon(data.Name, data.IconPath))
		r.renderer.iconPath = data.IconPath
		r.renderer.iconName = data.Name
	}
	r.renderer.lastName = ""
	r.renderer.Layout(r.Size())
}

// SetSelected toggles the blue selected background.
func (r *appRow) SetSelected(sel bool) {
	if r.selected == sel {
		return
	}
	r.selected = sel
	if r.renderer != nil {
		r.renderer.applyColors()
	}
}

func (r *appRow) CreateRenderer() fyne.WidgetRenderer {
	r.renderer = &appRowRenderer{row: r}
	r.renderer.build()
	return r.renderer
}

func (r *appRow) MinSize() fyne.Size { return fyne.NewSize(0, tableRowHeight) }

func (r *appRow) Tapped(*fyne.PointEvent) {
	r.table.SetSelected(r.index)
	if r.table.onSelect != nil {
		r.table.onSelect(r.index, r.data)
	}
}

func (r *appRow) MouseIn(*fyne.PointEvent) {
	r.hovered = true
	if r.renderer != nil {
		r.renderer.applyColors()
	}
}

func (r *appRow) MouseOut() {
	r.hovered = false
	if r.renderer != nil {
		r.renderer.applyColors()
	}
}

func (r *appRow) Cursor() desktop.Cursor { return desktop.PointerCursor }

type appRowRenderer struct {
	row *appRow

	bg      *canvas.Rectangle
	line    *canvas.Rectangle
	iconBox *fyne.Container
	name    *canvas.Text
	values  []*canvas.Text

	iconPath string
	iconName string
	lastName string
	lastW    float32
}

func (r *appRowRenderer) build() {
	p := uitheme.Current()
	r.bg = canvas.NewRectangle(color.Transparent)
	r.line = canvas.NewRectangle(p.Separator)

	r.iconBox = container.NewStack()

	r.name = canvas.NewText(r.row.data.Name, p.Text)
	r.name.TextSize = uitheme.FontTableName
	r.name.FontSource = uitheme.InterMedium()

	n := len(r.row.table.columns)
	r.values = make([]*canvas.Text, n)
	for i := 1; i < n; i++ {
		t := canvas.NewText("", p.Text)
		t.TextSize = uitheme.FontTableValue
		t.TextStyle = fyne.TextStyle{Monospace: true}
		t.Alignment = fyne.TextAlignTrailing
		r.values[i] = t
	}
	for j, v := range r.row.data.Values {
		if j+1 < len(r.values) && r.values[j+1] != nil {
			r.values[j+1].Text = v
		}
	}
	r.applyColors()
	if r.row.data.Name != "" || r.row.data.IconPath != "" {
		r.setIcon(r.row.table.icons.Icon(r.row.data.Name, r.row.data.IconPath))
		r.iconPath = r.row.data.IconPath
		r.iconName = r.row.data.Name
	}
}

func (r *appRowRenderer) setIcon(obj fyne.CanvasObject) {
	r.iconBox.RemoveAll()
	r.iconBox.Add(obj)
	r.iconBox.Resize(fyne.NewSize(tableIconSize, tableIconSize))
}

func (r *appRowRenderer) applyColors() {
	p := uitheme.Current()
	var fg color.Color = p.Text
	switch {
	case r.row.selected:
		r.bg.FillColor = p.SelectedRow
		fg = p.Text
	case r.row.hovered:
		r.bg.FillColor = p.HoverRow
		fg = p.Text
	default:
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	if r.name.Color != fg {
		r.name.Color = fg
		r.name.Refresh()
	}
	for _, v := range r.values {
		if v == nil {
			continue
		}
		if v.Color != fg {
			v.Color = fg
			v.Refresh()
		}
	}
}

func (r *appRowRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.line.Move(fyne.NewPos(0, size.Height-1))
	r.line.Resize(fyne.NewSize(size.Width, 1))

	cols := r.row.table.columns
	xs, ws, nameX, nameW := columnGeometry(cols, size.Width)

	iconY := (size.Height - tableIconSize) / 2
	r.iconBox.Move(fyne.NewPos(tableHPad, iconY))
	r.iconBox.Resize(fyne.NewSize(tableIconSize, tableIconSize))

	if nameW != r.lastW || r.row.data.Name != r.lastName {
		r.name.Text = Truncate(r.row.data.Name, nameW, uitheme.FontTableName, fyne.TextStyle{}, uitheme.InterMedium())
		r.name.Refresh()
		r.lastW = nameW
		r.lastName = r.row.data.Name
	}
	textY := (size.Height - 22) / 2
	r.name.Move(fyne.NewPos(nameX, textY))
	r.name.Resize(fyne.NewSize(nameW, 22))

	for i := 1; i < len(cols); i++ {
		if i >= len(r.values) || r.values[i] == nil {
			continue
		}
		r.values[i].Move(fyne.NewPos(xs[i], textY))
		r.values[i].Resize(fyne.NewSize(ws[i], 22))
	}
}

func (r *appRowRenderer) MinSize() fyne.Size { return fyne.NewSize(0, tableRowHeight) }

func (r *appRowRenderer) Refresh() {
	r.line.FillColor = uitheme.Current().Separator
	r.line.Refresh()
	r.applyColors()
	r.Layout(r.row.Size())
}

func (r *appRowRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg, r.line, r.iconBox, r.name}
	for i := 1; i < len(r.values); i++ {
		if r.values[i] != nil {
			objs = append(objs, r.values[i])
		}
	}
	return objs
}

func (r *appRowRenderer) Destroy() {}

// tableHeader draws the column titles and handles click-to-sort.
type tableHeader struct {
	widget.BaseWidget
	table *AppTable

	bg     *canvas.Rectangle
	line   *canvas.Rectangle
	labels []*canvas.Text
}

func (h *tableHeader) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()
	h.bg = canvas.NewRectangle(p.TableHeader)
	h.line = canvas.NewRectangle(p.Border)
	n := len(h.table.columns)
	h.labels = make([]*canvas.Text, n)
	for i := 0; i < n; i++ {
		t := canvas.NewText(h.table.headerLabel(i), p.TextSecondary)
		t.TextSize = uitheme.FontTableHeader
		t.FontSource = uitheme.InterSemiBold()
		if i > 0 {
			t.Alignment = fyne.TextAlignTrailing
		}
		h.labels[i] = t
	}
	return &tableHeaderRenderer{header: h}
}

func (h *tableHeader) Tapped(ev *fyne.PointEvent) {
	cols := h.table.columns
	xs, ws, _, _ := columnGeometry(cols, h.Size().Width)
	col := 0
	for i := 1; i < len(cols); i++ {
		if ev.Position.X >= xs[i]-tableColGap/2 && ev.Position.X <= xs[i]+ws[i]+tableColGap/2 {
			col = i
			break
		}
	}
	if h.table.onSort != nil {
		h.table.onSort(col)
	}
}

func (h *tableHeader) MouseIn(*fyne.PointEvent)       {}
func (h *tableHeader) MouseOut()                      {}
func (h *tableHeader) MouseMoved(*desktop.MouseEvent) {}
func (h *tableHeader) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (h *tableHeader) MinSize() fyne.Size { return fyne.NewSize(0, tableHeaderHeight) }

type tableHeaderRenderer struct {
	header *tableHeader
}

func (r *tableHeaderRenderer) Layout(size fyne.Size) {
	h := r.header
	h.bg.Move(fyne.NewPos(0, 0))
	h.bg.Resize(size)
	h.line.Move(fyne.NewPos(0, size.Height-1))
	h.line.Resize(fyne.NewSize(size.Width, 1))
	cols := h.table.columns
	xs, ws, _, _ := columnGeometry(cols, size.Width)
	y := (size.Height - 20) / 2
	for i := 1; i < len(cols); i++ {
		h.labels[i].Move(fyne.NewPos(xs[i], y))
		h.labels[i].Resize(fyne.NewSize(ws[i], 20))
	}
	firstW := size.Width - tableHPad*2 - tableIconSize - 8
	if len(cols) > 1 {
		firstW = xs[1] - tableHPad - tableColGap
	}
	h.labels[0].Move(fyne.NewPos(tableHPad, y))
	h.labels[0].Resize(fyne.NewSize(firstW, 20))
}

func (r *tableHeaderRenderer) MinSize() fyne.Size { return fyne.NewSize(0, tableHeaderHeight) }

func (r *tableHeaderRenderer) Refresh() {
	p := uitheme.Current()
	for i, l := range r.header.labels {
		l.Text = r.header.table.headerLabel(i)
		if i == r.header.table.sortCol {
			l.Color = p.Text
		} else {
			l.Color = p.TextSecondary
		}
		l.Refresh()
	}
	r.Layout(r.header.Size())
}

func (r *tableHeaderRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.header.bg, r.header.line}
	for _, l := range r.header.labels {
		objs = append(objs, l)
	}
	return objs
}

func (r *tableHeaderRenderer) Destroy() {}
