package widgets

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uitheme "monitor/internal/ui/theme"
)

var (
	segmentedHeight = uitheme.SegmentedHeight
	segmentedWidth  = uitheme.SegmentedWidth
	segmentPadding  = uitheme.SegmentPadding
	segmentedRadius = uitheme.SegmentedRadius
)

const segmentSlide = 180 * time.Millisecond

// Segmented is a macOS-style segmented control used to switch tabs. The
// selected "thumb" slides between segments instead of jumping.
type Segmented struct {
	widget.BaseWidget

	options  []string
	selected int
	onChange func(int)

	items    []*segItem
	renderer *segmentedRenderer
}

// NewSegmented creates a control; onChange is optional.
func NewSegmented(options []string, onChange func(int)) *Segmented {
	s := &Segmented{options: options, onChange: onChange}
	s.ExtendBaseWidget(s)
	return s
}

// Selected returns the active index.
func (s *Segmented) Selected() int { return s.selected }

// Select changes the active index without firing onChange.
func (s *Segmented) Select(i int) {
	if i < 0 || i >= len(s.options) || i == s.selected {
		return
	}
	s.selected = i
	s.sync(true)
}

// SetSelected changes the active index and fires onChange.
func (s *Segmented) SetSelected(i int) {
	if i < 0 || i >= len(s.options) {
		return
	}
	changed := i != s.selected
	s.selected = i
	s.sync(true)
	if changed && s.onChange != nil {
		s.onChange(i)
	}
}

func (s *Segmented) sync(slide bool) {
	for i, it := range s.items {
		it.selected = i == s.selected
		it.Refresh()
	}
	if s.renderer != nil {
		s.renderer.moveThumb(slide)
	}
}

// MinSize keeps the control compact, like the mockup.
func (s *Segmented) MinSize() fyne.Size {
	return fyne.NewSize(segmentedWidth*float32(len(s.options)), segmentedHeight)
}

func (s *Segmented) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()
	r := &segmentedRenderer{s: s}

	r.track = canvas.NewRectangle(p.SegmentTrack)
	r.track.CornerRadius = segmentedRadius
	r.track.StrokeColor = p.SegmentBorder
	r.track.StrokeWidth = 1

	r.thumb = canvas.NewRectangle(p.SegmentActive)
	r.thumb.CornerRadius = thumbRadius()
	r.thumb.StrokeColor = p.SegmentBorder
	r.thumb.StrokeWidth = 1
	r.thumb.Shadow = canvas.Shadow{
		Color:      uitheme.Alpha(color.Black, 26),
		BlurRadius: 6,
		Offset:     fyne.NewPos(0, 1),
		Variant:    canvas.BoxShadow,
	}

	items := make([]fyne.CanvasObject, len(s.options))
	for i, label := range s.options {
		it := &segItem{label: label, selected: i == s.selected}
		it.ExtendBaseWidget(it)
		idx := i
		it.onTap = func() {
			s.SetSelected(idx)
		}
		r.items = append(r.items, it)
		items[i] = it
	}
	s.items = r.items
	r.content = container.New(&segmentLayout{n: len(s.options), pad: segmentPadding}, items...)
	s.renderer = r
	return r
}

type segmentedRenderer struct {
	s       *Segmented
	track   *canvas.Rectangle
	thumb   *canvas.Rectangle
	items   []*segItem
	content *fyne.Container
	anim    *fyne.Animation
}

func (r *segmentedRenderer) Layout(size fyne.Size) {
	r.track.Resize(size)
	r.track.Move(fyne.NewPos(0, 0))
	r.content.Resize(size)
	r.content.Move(fyne.NewPos(0, 0))
	r.placeThumb(r.s.selected)
}

func (r *segmentedRenderer) MinSize() fyne.Size { return r.s.MinSize() }

func (r *segmentedRenderer) Refresh() {
	p := uitheme.Current()
	r.track.FillColor = p.SegmentTrack
	r.track.StrokeColor = p.SegmentBorder
	r.track.CornerRadius = segmentedRadius
	r.track.Refresh()
	r.thumb.FillColor = p.SegmentActive
	r.thumb.StrokeColor = p.SegmentBorder
	r.thumb.CornerRadius = thumbRadius()
	r.thumb.Refresh()
	r.Layout(r.s.Size())
	for _, it := range r.items {
		it.Refresh()
	}
}

// thumbRadius keeps the active thumb's corners concentric with the track.
func thumbRadius() float32 {
	r := segmentedRadius - segmentPadding
	if r < 0 {
		return 0
	}
	return r
}

func (r *segmentedRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.thumb, r.content}
}

func (r *segmentedRenderer) Destroy() {
	if r.anim != nil {
		r.anim.Stop()
		r.anim = nil
	}
}

// segmentRect returns the thumb geometry for the given index.
func segmentRect(size fyne.Size, n, index int) (fyne.Position, fyne.Size) {
	if n <= 0 {
		return fyne.NewPos(0, 0), fyne.NewSize(0, 0)
	}
	w := (size.Width - segmentPadding*2) / float32(n)
	h := size.Height - segmentPadding*2
	return fyne.NewPos(segmentPadding+float32(index)*w, segmentPadding), fyne.NewSize(w, h)
}

// placeThumb positions the thumb immediately, without animation.
func (r *segmentedRenderer) placeThumb(index int) {
	pos, size := segmentRect(r.s.Size(), len(r.s.options), index)
	r.thumb.Move(pos)
	r.thumb.Resize(size)
}

// moveThumb slides the thumb to the selected segment.
func (r *segmentedRenderer) moveThumb(animate bool) {
	if r.thumb == nil {
		return
	}
	size := r.s.Size()
	if size.Width <= 0 {
		return
	}
	toPos, toSize := segmentRect(size, len(r.s.options), r.s.selected)
	if !animate {
		r.placeThumb(r.s.selected)
		return
	}

	if r.anim != nil {
		r.anim.Stop()
		r.anim = nil
	}

	from := r.thumb.Position()
	fromSize := r.thumb.Size()
	dx := toPos.X - from.X
	dw := toSize.Width - fromSize.Width

	anim := fyne.NewAnimation(segmentSlide, func(t float32) {
		e := easeOutCubic(float64(t))
		r.thumb.Move(fyne.NewPos(from.X+float32(dx*float32(e)), toPos.Y))
		r.thumb.Resize(fyne.NewSize(fromSize.Width+float32(dw*float32(e)), toSize.Height))
		if t >= 1 {
			r.placeThumb(r.s.selected)
		}
	})
	anim.Curve = fyne.AnimationEaseOut
	r.anim = anim
	anim.Start()
}

func easeOutCubic(t float64) float64 {
	return 1 - math.Pow(1-t, 3)
}

type segmentLayout struct {
	n   int
	pad float32
}

func (l *segmentLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, segmentedHeight)
}

func (l *segmentLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if l.n == 0 {
		return
	}
	w := (size.Width - l.pad*2) / float32(l.n)
	h := size.Height - l.pad*2
	for i, o := range objs {
		o.Move(fyne.NewPos(l.pad+float32(i)*w, l.pad))
		o.Resize(fyne.NewSize(w, h))
	}
}

// segItem is one tab inside the segmented control.
type segItem struct {
	widget.BaseWidget

	label    string
	selected bool
	hovered  bool
	onTap    func()

	bg  *canvas.Rectangle
	txt *canvas.Text
}

func (s *segItem) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()
	s.bg = canvas.NewRectangle(color.Transparent)
	s.bg.CornerRadius = thumbRadius()
	s.txt = canvas.NewText(s.label, p.Text)
	s.txt.TextSize = uitheme.FontTab
	s.txt.FontSource = uitheme.InterMedium()
	s.txt.Alignment = fyne.TextAlignCenter
	return widget.NewSimpleRenderer(container.NewStack(s.bg, container.NewCenter(s.txt)))
}

func (s *segItem) Refresh() {
	if s.bg == nil {
		return
	}
	p := uitheme.Current()
	s.bg.CornerRadius = thumbRadius()
	switch {
	case s.selected:
		s.bg.FillColor = color.Transparent
		s.txt.Color = p.Text
		s.txt.FontSource = uitheme.InterSemiBold()
	case s.hovered:
		s.bg.FillColor = uitheme.Alpha(p.Text, 8)
		s.txt.Color = p.Text
		s.txt.FontSource = uitheme.InterMedium()
	default:
		s.bg.FillColor = color.Transparent
		s.txt.Color = p.TextSecondary
		s.txt.FontSource = uitheme.InterMedium()
	}
	s.bg.Refresh()
	s.txt.Refresh()
}

func (s *segItem) Tapped(_ *fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
}

func (s *segItem) MouseIn(_ *fyne.PointEvent) {
	s.hovered = true
	s.Refresh()
}

func (s *segItem) MouseOut() {
	s.hovered = false
	s.Refresh()
}

func (s *segItem) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (s *segItem) MinSize() fyne.Size {
	return fyne.NewSize(0, segmentedHeight-segmentPadding*2)
}
