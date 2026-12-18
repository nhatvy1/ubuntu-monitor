package widgets

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	uitheme "monitor/internal/ui/theme"
)

// MeterBar is a slim rounded progress bar used for cores, disks and the tray.
type MeterBar struct {
	widget.BaseWidget

	value      float64
	fillColor  color.Color
	trackColor color.Color
	height     float32

	track *canvas.Rectangle
	fill  *canvas.Rectangle
}

// NewMeterBar creates a meter with the given accent colour. Values are 0..100.
func NewMeterBar(fill color.Color) *MeterBar {
	m := &MeterBar{fillColor: fill, height: 8}
	m.ExtendBaseWidget(m)
	return m
}

// SetHeight changes the bar thickness (default 8px, tray uses 6px).
func (m *MeterBar) SetHeight(h float32) {
	if m.height == h {
		return
	}
	m.height = h
	if m.track != nil {
		m.track.Resize(fyne.NewSize(m.track.Size().Width, h))
	}
	m.Refresh()
}

// SetColor changes the accent colour of the filled part.
func (m *MeterBar) SetColor(c color.Color) {
	m.fillColor = c
	if m.fill != nil {
		m.fill.FillColor = c
		m.fill.Refresh()
	}
}

// SetValue updates the meter, clamping the value to 0..100.
func (m *MeterBar) SetValue(v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	v = math.Max(0, math.Min(100, v))
	if math.Abs(v-m.value) < 0.05 {
		return
	}
	m.value = v
	m.Refresh()
}

// Value returns the current percentage.
func (m *MeterBar) Value() float64 { return m.value }

// MinSize gives the bar a sensible width inside horizontal containers.
func (m *MeterBar) MinSize() fyne.Size {
	return fyne.NewSize(40, m.height)
}

func (m *MeterBar) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()
	if m.trackColor == nil {
		m.trackColor = p.Border
	}
	if m.fillColor == nil {
		m.fillColor = p.Blue
	}
	m.track = canvas.NewRectangle(m.trackColor)
	m.track.CornerRadius = m.height / 2

	m.fill = canvas.NewRectangle(m.fillColor)
	m.fill.CornerRadius = m.height / 2

	content := container.New(&fractionLayout{m: m}, m.track, m.fill)
	return widget.NewSimpleRenderer(content)
}

// fractionLayout places the track full size and the fill as a fraction of it.
type fractionLayout struct{ m *MeterBar }

func (l *fractionLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(40, l.m.height)
}

func (l *fractionLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	y := (size.Height - l.m.height) / 2
	if y < 0 {
		y = 0
	}
	objs[0].Move(fyne.NewPos(0, y))
	objs[0].Resize(fyne.NewSize(size.Width, l.m.height))

	w := size.Width * float32(l.m.value/100)
	if w < 0 {
		w = 0
	}
	objs[1].Move(fyne.NewPos(0, y))
	objs[1].Resize(fyne.NewSize(w, l.m.height))
}
