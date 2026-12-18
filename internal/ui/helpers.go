// Package ui builds the main window.
package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
	"monitor/internal/ui/widgets"
)

// tabView is implemented by the CPU, Memory and Disk tabs.
type tabView interface {
	Object() fyne.CanvasObject
	Update(history []metrics.Snapshot, latest metrics.Snapshot)
	Search(query string)
	SelectApp(name string)
}

// legendEntry is one coloured dot + caption in a card header.
type legendEntry struct {
	color color.Color
	label string
}

// legend builds the right-hand legend of a chart card.
func legend(entries ...legendEntry) fyne.CanvasObject {
	p := uitheme.Current()
	objects := make([]fyne.CanvasObject, 0, len(entries)*2+2)
	for i, e := range entries {
		dot := canvas.NewRectangle(e.color)
		dot.CornerRadius = 2
		dot.SetMinSize(fyne.NewSize(9, 9))
		objects = append(objects, container.NewCenter(dot), widgets.Caption(e.label, p.TextSecondary))
		if i < len(entries)-1 {
			spacer := canvas.NewRectangle(color.Transparent)
			spacer.SetMinSize(fyne.NewSize(8, 1))
			objects = append(objects, spacer)
		}
	}
	last := canvas.NewRectangle(color.Transparent)
	last.SetMinSize(fyne.NewSize(10, 1))
	objects = append(objects, last, widgets.Caption("Last 60 s", p.TextTertiary))
	return container.NewHBox(objects...)
}

// fixedHeight forces a canvas object to a given height while filling width.
func fixedHeight(h float32, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&heightLayout{height: h}, obj)
}

type heightLayout struct{ height float32 }

func (l *heightLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	if len(objs) > 0 {
		w = objs[0].MinSize().Width
	}
	return fyne.NewSize(w, l.height)
}

func (l *heightLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(size.Width, size.Height))
	}
}

// fixedWidth forces a canvas object to a fixed width, filling the height.
func fixedWidth(w float32, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&widthLayout{width: w}, obj)
}

type widthLayout struct{ width float32 }

func (l *widthLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	if len(objs) > 0 {
		h = objs[0].MinSize().Height
	}
	return fyne.NewSize(l.width, h)
}

func (l *widthLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(size.Width, size.Height))
	}
}

// gap inserts a fixed vertical gap.
func gap(h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(1, h))
	return r
}

// gapH inserts a fixed horizontal gap.
func gapH(w float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, 1))
	return r
}

// smallDot is a 9px rounded colour swatch used in legends.
func smallDot(c color.Color) fyne.CanvasObject {
	r := canvas.NewRectangle(c)
	r.CornerRadius = 2
	r.SetMinSize(fyne.NewSize(9, 9))
	return container.NewCenter(r)
}
