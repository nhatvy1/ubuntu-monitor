package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"monitor/internal/metrics"
	"monitor/internal/store"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

// App is the main window controller.
type App struct {
	fyneApp fyne.App
	win     fyne.Window
	history *store.History
	icons   *widgets.IconCache
	host    hostInfo

	tabs   []tabView
	active int

	search  *widget.Entry
	seg     *widgets.Segmented
	content *fyne.Container
	footer  *canvas.Text
	root    fyne.CanvasObject

	veil     *canvas.Rectangle
	fadeAnim *fyne.Animation

	last    metrics.Snapshot
	hasData bool
	dirty   []bool
}

// NewApp wires the main window.
func NewApp(fyneApp fyne.App, history *store.History) *App {
	a := &App{
		fyneApp: fyneApp,
		history: history,
		icons:   widgets.NewIconCache(),
		host:    readHostInfo(),
		active:  0,
		dirty:   []bool{false, false, false},
	}
	a.win = fyneApp.NewWindow("Activity Monitor")
	a.win.SetPadded(false)
	a.win.Resize(fyne.NewSize(1080, 720))
	a.win.CenterOnScreen()
	a.win.SetCloseIntercept(func() { a.win.Hide() })
	a.win.SetIcon(AppIcon())
	a.build()
	return a
}

// Window exposes the underlying Fyne window (tray needs Show/Hide).
func (a *App) Window() fyne.Window { return a.win }

// Show brings the window back from the tray.
func (a *App) Show() {
	a.win.Show()
	a.win.RequestFocus()
}

func (a *App) build() {
	p := uitheme.Current()

	if a.fadeAnim != nil {
		a.fadeAnim.Stop()
		a.fadeAnim = nil
	}

	a.tabs = []tabView{
		newCPUTab(a.icons),
		newMemoryTab(a.icons),
		newDiskTab(a.icons),
	}

	a.content = container.NewStack()
	for i, tab := range a.tabs {
		obj := tab.Object()
		obj.Hide()
		a.content.Add(obj)
		if i == a.active {
			obj.Show()
		}
	}
	// The veil fades the new tab in from the content background, so switching
	// tabs no longer flashes a hard cut.
	a.veil = canvas.NewRectangle(color.Transparent)
	a.veil.Hide()
	a.content.Add(a.veil)

	a.seg = widgets.NewSegmented([]string{"CPU", "Memory", "Disk"}, func(i int) {
		a.setTab(i)
	})
	a.seg.Select(a.active)

	a.search = widget.NewEntry()
	a.search.SetPlaceHolder("Search processes")
	a.search.SetIcon(fynetheme.SearchIcon())
	a.search.OnChanged = func(q string) {
		if a.active >= 0 && a.active < len(a.tabs) {
			a.tabs[a.active].Search(q)
		}
	}

	// Single-row toolbar: segmented tabs on the left, search on the right.
	left := container.New(vCenter{}, a.seg)

	searchWrap := container.NewGridWrap(fyne.NewSize(uitheme.SearchWidth, uitheme.SearchHeight), a.search)
	toolbarInner := container.NewBorder(
		nil, nil,
		left,
		container.NewCenter(searchWrap),
		nil,
	)
	toolbar := container.NewStack(
		canvas.NewRectangle(p.Card),
		container.New(layout.NewCustomPaddedLayout(uitheme.ToolbarPadY, uitheme.ToolbarPadY, uitheme.ToolbarPadX, uitheme.ToolbarPadX), toolbarInner),
		container.NewVBox(layout.NewSpacer(), widgets.Divider(p.Border)),
	)

	// Bottom status strip with host, OS and uptime plus refresh cadence.
	a.footer = widgets.Text("", uitheme.FontFooter, false, p.TextSecondary)
	updated := widgets.Text("Updated every 1 s", uitheme.FontFooter, false, p.TextSecondary)
	a.updateFooter(time.Now())
	footerInner := container.NewBorder(
		nil, nil,
		container.New(vCenter{}, a.footer),
		container.New(vCenter{}, updated),
		nil,
	)
	footer := container.NewStack(
		canvas.NewRectangle(p.Titlebar),
		container.NewBorder(
			widgets.Divider(p.BorderStrong), nil, nil, nil,
			container.New(layout.NewCustomPaddedLayout(0, 0, 16, 16), footerInner),
		),
	)

	body := container.NewStack(canvas.NewRectangle(p.Card), a.content)
	top := fixedHeight(uitheme.ToolbarHeight, toolbar)
	a.root = container.NewBorder(top, fixedHeight(32, footer), nil, nil, body)
	a.win.SetContent(a.root)
}

func (a *App) updateFooter(now time.Time) {
	if a.footer != nil {
		text := a.host.summary(now)
		if a.footer.Text != text {
			a.footer.Text = text
			a.footer.Refresh()
		}
	}
}

// Rebuild recreates the widget tree; used after a light/dark theme switch.
func (a *App) Rebuild() {
	query := a.search.Text
	active := a.active
	a.build()
	a.seg.Select(active)
	a.active = active
	if query != "" {
		a.search.SetText(query)
		a.tabs[active].Search(query)
	}
	a.dirty = []bool{true, true, true}
	if a.hasData {
		a.render(a.history.All(), a.last)
	}
}

func (a *App) setTab(i int) {
	if i < 0 || i >= len(a.tabs) || i == a.active {
		return
	}
	for idx, tab := range a.tabs {
		obj := tab.Object()
		if idx == i {
			obj.Show()
		} else {
			obj.Hide()
		}
	}
	a.active = i
	if a.dirty[i] && a.hasData {
		a.tabs[i].Update(a.history.All(), a.last)
		a.dirty[i] = false
	}
	if a.search.Text != "" {
		a.tabs[i].Search(a.search.Text)
	}
	a.content.Refresh()
	a.fadeIn()
}

// fadeIn briefly covers the content with the content background and fades it
// out. Fyne has no per-widget opacity, so this reads as a cross-fade between
// the old and the new tab.
func (a *App) fadeIn() {
	if a.veil == nil {
		return
	}
	if a.fadeAnim != nil {
		a.fadeAnim.Stop()
		a.fadeAnim = nil
	}
	p := uitheme.Current()
	veil := a.veil
	veil.FillColor = uitheme.Alpha(p.Card, 210)
	veil.Show()

	anim := fyne.NewAnimation(200*time.Millisecond, func(t float32) {
		if t >= 1 {
			veil.Hide()
			return
		}
		veil.FillColor = uitheme.Alpha(p.Card, uint8(210*(1-t)))
		veil.Refresh()
	})
	anim.Curve = fyne.AnimationEaseOut
	a.fadeAnim = anim
	anim.Start()
}

// SelectApp opens the window, switches to the application table and highlights
// the requested application.
func (a *App) SelectApp(name string) {
	a.seg.Select(0)
	a.setTab(0)
	a.search.SetText("")
	a.tabs[0].SelectApp(name)
	a.Show()
}

// Update renders a snapshot. Safe to call from a background goroutine.
func (a *App) Update(snap metrics.Snapshot) {
	history := a.history.All()
	fyne.Do(func() {
		a.last = snap
		a.hasData = true
		for i := range a.dirty {
			if i != a.active {
				a.dirty[i] = true
			}
		}
		a.render(history, snap)
	})
}

func (a *App) render(history []metrics.Snapshot, snap metrics.Snapshot) {
	a.updateFooter(time.Now())
	if a.active < 0 || a.active >= len(a.tabs) {
		return
	}
	a.tabs[a.active].Update(history, snap)
	a.dirty[a.active] = false
}

// FocusSearch focuses the search field (Ctrl+F).
func (a *App) FocusSearch() {
	a.win.Canvas().Focus(a.search)
}

// Quit closes the application for real.
func (a *App) Quit() {
	a.fyneApp.Quit()
}

// appMark is the small "activity bars" logo shown in the quick-view header.
func appMark(p uitheme.Palette) fyne.CanvasObject {
	bg := canvas.NewRectangle(p.Blue)
	bg.CornerRadius = 5
	return container.NewStack(bg, container.New(&markLayout{}, markBar(), markBar(), markBar()))
}

func markBar() fyne.CanvasObject {
	r := canvas.NewRectangle(color.White)
	r.CornerRadius = 1.5
	return r
}

type markLayout struct{}

func (l *markLayout) MinSize(_ []fyne.CanvasObject) fyne.Size { return fyne.NewSize(20, 20) }

func (l *markLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	heights := []float32{7, 13, 9}
	const barW float32 = 3.5
	const barGap float32 = 3
	total := 3*barW + 2*barGap
	x := (size.Width - total) / 2
	for i, o := range objs {
		h := heights[i%len(heights)]
		o.Resize(fyne.NewSize(barW, h))
		o.Move(fyne.NewPos(x+float32(i)*(barW+barGap), (size.Height-h)/2))
	}
}
