package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	uitheme "monitor/internal/ui/theme"
)

// Stat is a label + big number pair, updated in place.
type Stat struct {
	label *canvas.Text
	value *canvas.Text
	box   fyne.CanvasObject
	size  float32
}

// NewStat creates a stat block with a caption and a large value.
func NewStat(label string) *Stat {
	return NewStatSize(label, uitheme.FontValue)
}

// NewStatSize allows smaller values for side cards.
func NewStatSize(label string, size float32) *Stat {
	p := uitheme.Current()
	s := &Stat{
		label: Caption(label, p.TextSecondary),
		value: Text("—", size, true, p.Text),
		size:  size,
	}
	s.box = container.NewVBox(
		s.label,
		s.value,
	)
	return s
}

// Object returns the canvas object to embed.
func (s *Stat) Object() fyne.CanvasObject { return s.box }

// SetValue updates the big number.
func (s *Stat) SetValue(v string) {
	if s.value.Text == v {
		return
	}
	s.value.Text = v
	s.value.Refresh()
}

// InlineStat is a compact "Label        value" row used in the side column.
type InlineStat struct {
	label *canvas.Text
	value *canvas.Text
	box   fyne.CanvasObject
}

// NewInlineStat builds a row with the label on the left and the value on the right.
func NewInlineStat(label string) *InlineStat {
	p := uitheme.Current()
	s := &InlineStat{
		label: Body(label, p.TextSecondary),
		value: Medium("—", p.Text),
	}
	s.value.Alignment = fyne.TextAlignTrailing
	row := container.NewBorder(nil, nil, s.label, container.New(&fixedWidthLayout{width: 108, align: layoutAlignRight}, s.value), nil)
	s.box = container.New(layout.NewCustomPaddedLayout(4, 4, 0, 0), row)
	return s
}

// Object returns the canvas object to embed.
func (s *InlineStat) Object() fyne.CanvasObject { return s.box }

// SetValue updates the value text.
func (s *InlineStat) SetValue(v string) {
	if s.value.Text == v {
		return
	}
	s.value.Text = v
	s.value.Refresh()
}

// NewKeyValue builds a label/value pair with the value right aligned and bold.
func NewKeyValue(label string, col color.Color) (*canvas.Text, *canvas.Text, fyne.CanvasObject) {
	l := Body(label, col)
	v := Medium("—", uitheme.Current().Text)
	v.Alignment = fyne.TextAlignTrailing
	box := container.NewBorder(nil, nil, l, container.New(&fixedWidthLayout{width: 108, align: layoutAlignRight}, v), nil)
	return l, v, box
}

type layoutAlign int

const (
	layoutAlignRight layoutAlign = iota
	layoutAlignLeft
)

type fixedWidthLayout struct {
	width float32
	align layoutAlign
}

func (l *fixedWidthLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.width, 0)
}

func (l *fixedWidthLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		w := l.width
		if w > size.Width {
			w = size.Width
		}
		x := size.Width - w
		if l.align == layoutAlignLeft {
			x = 0
		}
		o.Resize(fyne.NewSize(w, size.Height))
		o.Move(fyne.NewPos(x, 0))
	}
}
