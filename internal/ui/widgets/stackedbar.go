package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// Segment is one portion of a StackedBar (values are relative, not necessarily
// percentages).
type Segment struct {
	Value float64
	Color color.Color
}

// StackedBar draws a single rounded bar split into proportional coloured
// segments, used for the Used / Cached / Free breakdown.
type StackedBar struct {
	widget.BaseWidget

	segments []Segment
	height   float32

	rects []*canvas.Rectangle
	track *canvas.Rectangle
}

// NewStackedBar creates an empty stacked bar.
func NewStackedBar() *StackedBar {
	s := &StackedBar{height: 10}
	s.ExtendBaseWidget(s)
	return s
}

// SetSegments replaces the bar contents.
func (s *StackedBar) SetSegments(segs []Segment) {
	s.segments = segs
	s.Refresh()
}

// SetHeight changes the bar thickness.
func (s *StackedBar) SetHeight(h float32) {
	s.height = h
	s.Refresh()
}

// MinSize gives the bar a filling width.
func (s *StackedBar) MinSize() fyne.Size { return fyne.NewSize(40, s.height) }

func (s *StackedBar) CreateRenderer() fyne.WidgetRenderer {
	s.track = canvas.NewRectangle(color.Transparent)
	r := &stackedRenderer{bar: s}
	r.rebuild()
	return r
}

type stackedRenderer struct {
	bar     *StackedBar
	objects []fyne.CanvasObject
}

func (r *stackedRenderer) rebuild() {
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.bar.track)
	for range r.bar.segments {
		rect := canvas.NewRectangle(color.Transparent)
		rect.CornerRadius = r.bar.height / 2
		r.objects = append(r.objects, rect)
	}
}

func (r *stackedRenderer) ensure() {
	if len(r.objects) != len(r.bar.segments)+1 {
		r.rebuild()
	}
}

func (r *stackedRenderer) Layout(size fyne.Size) {
	r.ensure()
	r.bar.track.Move(fyne.NewPos(0, 0))
	r.bar.track.Resize(size)

	var total float64
	for _, s := range r.bar.segments {
		if s.Value > 0 {
			total += s.Value
		}
	}
	if total <= 0 {
		return
	}
	x := float32(0)
	for i, s := range r.bar.segments {
		w := float32(float64(size.Width) * (s.Value / total))
		rect := r.objects[i+1].(*canvas.Rectangle)
		rect.FillColor = s.Color
		rect.CornerRadius = 0
		rect.TopLeftCornerRadius, rect.BottomLeftCornerRadius = 0, 0
		rect.TopRightCornerRadius, rect.BottomRightCornerRadius = 0, 0
		if i == 0 {
			rect.TopLeftCornerRadius, rect.BottomLeftCornerRadius = r.bar.height/2, r.bar.height/2
		}
		if i == len(r.bar.segments)-1 {
			rect.TopRightCornerRadius, rect.BottomRightCornerRadius = r.bar.height/2, r.bar.height/2
		}
		rect.Move(fyne.NewPos(x, 0))
		rect.Resize(fyne.NewSize(w, size.Height))
		rect.Refresh()
		x += w
	}
}

func (r *stackedRenderer) MinSize() fyne.Size { return fyne.NewSize(40, r.bar.height) }

func (r *stackedRenderer) Refresh() {
	r.ensure()
	r.Layout(r.bar.Size())
	r.bar.track.Refresh()
}

func (r *stackedRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *stackedRenderer) Destroy() {}
