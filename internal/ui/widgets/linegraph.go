package widgets

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uitheme "monitor/internal/ui/theme"
)

// Series is one line (optionally with a filled area) on a LineGraph.
type Series struct {
	Values []float64
	Color  color.Color
	Fill   color.Color // nil disables the filled area
}

// LineGraph is a compact, dependency-free area/line chart rendered as a raster.
// It redraws a single canvas object, so it stays cheap even at 1 Hz.
type LineGraph struct {
	widget.BaseWidget

	series []Series
	max    float64 // 0 means auto-scale (minimum 1)
	grid   color.Color

	raster *canvas.Raster
}

// NewLineGraph creates an empty graph.
func NewLineGraph() *LineGraph {
	g := &LineGraph{grid: uitheme.Current().GridLine}
	g.ExtendBaseWidget(g)
	return g
}

// SetMax fixes the vertical scale (for example 100 for percentages).
func (g *LineGraph) SetMax(v float64) {
	g.max = v
	g.refresh()
}

// SetSeries replaces the data and repaints.
func (g *LineGraph) SetSeries(s ...Series) {
	g.series = s
	g.refresh()
}

func (g *LineGraph) refresh() {
	if g.raster != nil {
		g.raster.Refresh()
	}
}

// MinSize gives charts room to breathe inside cards.
func (g *LineGraph) MinSize() fyne.Size {
	return fyne.NewSize(120, 90)
}

func (g *LineGraph) CreateRenderer() fyne.WidgetRenderer {
	g.raster = canvas.NewRaster(g.draw)
	return widget.NewSimpleRenderer(g.raster)
}

func (g *LineGraph) draw(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if w <= 1 || h <= 1 {
		return img
	}
	p := uitheme.Current()
	if g.grid == nil {
		g.grid = p.GridLine
	}

	// Horizontal grid: 25 / 50 / 75 percent plus a baseline.
	for _, f := range []float64{0.25, 0.5, 0.75} {
		y := int(math.Round(float64(h-1) * (1 - f)))
		hLine(img, y, p.GridLine)
	}
	hLine(img, h-1, p.Separator)

	max := g.max
	if max <= 0 {
		for _, s := range g.series {
			for _, v := range s.Values {
				if !math.IsNaN(v) && v > max {
					max = v
				}
			}
		}
		if max < 1 {
			max = 1
		}
		max *= 1.15
	}

	for _, s := range g.series {
		drawSeries(img, s, max)
	}
	return img
}

func drawSeries(img *image.RGBA, s Series, max float64) {
	n := len(s.Values)
	if n == 0 {
		return
	}
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()

	yFor := func(i int) float32 {
		v := s.Values[i]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		f := v / max
		f = math.Max(0, math.Min(1, f))
		return float32(h-1) - float32(f)*float32(h-1)
	}
	point := func(i int) (float32, float32) {
		var x float32
		if n == 1 {
			x = float32(w - 1)
		} else {
			x = float32(i) * float32(w-1) / float32(n-1)
		}
		return x, yFor(i)
	}

	if s.Fill != nil && n > 1 {
		// One fill pass per pixel column: interpolating between samples keeps
		// the area uniform (filling per segment double-blends the shared
		// boundary columns, which shows up as vertical banding).
		for x := 0; x < w; x++ {
			pos := float64(x) / float64(w-1) * float64(n-1)
			i := int(pos)
			if i >= n-1 {
				i = n - 2
			}
			t := float32(pos - float64(i))
			y := yFor(i) + (yFor(i+1)-yFor(i))*t
			fillColumn(img, x, int(y), h, s.Fill)
		}
	}

	col := s.Color
	if col == nil {
		return
	}
	prevX, prevY := point(0)
	for i := 1; i < n; i++ {
		x, y := point(i)
		strokeSegment(img, prevX, prevY, x, y, col, 2)
		prevX, prevY = x, y
	}
	if n == 1 {
		strokeSegment(img, prevX, prevY, prevX, prevY, col, 2)
	}
}

func hLine(img *image.RGBA, y int, c color.Color) {
	b := img.Bounds()
	if y < b.Min.Y || y >= b.Max.Y {
		return
	}
	n := toNRGBA(c)
	for x := b.Min.X; x < b.Max.X; x++ {
		blend(img, x, y, n)
	}
}

func fillColumn(img *image.RGBA, x, y, h int, c color.Color) {
	b := img.Bounds()
	if x < b.Min.X || x >= b.Max.X {
		return
	}
	if y < 0 {
		y = 0
	}
	n := toNRGBA(c)
	for yy := y; yy < h; yy++ {
		blend(img, x, yy, n)
	}
}

// strokeSegment paints a 2px thick continuous line; x must be monotonically
// increasing within a series, which is always true for time-series charts.
func strokeSegment(img *image.RGBA, x0, y0, x1, y1 float32, c color.Color, thickness int) {
	if x1 < x0 {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	n := toNRGBA(c)
	start := int(math.Floor(float64(x0)))
	end := int(math.Ceil(float64(x1)))
	prevY := int(math.Round(float64(y0)))
	if end == start {
		paintDot(img, start, prevY, n, thickness)
		return
	}
	for x := start; x <= end; x++ {
		t := (float32(x) - x0) / (x1 - x0)
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		y := int(math.Round(float64(y0 + (y1-y0)*t)))
		lo, hi := prevY, y
		if lo > hi {
			lo, hi = hi, lo
		}
		for yy := lo; yy <= hi; yy++ {
			paintDot(img, x, yy, n, thickness)
		}
		prevY = y
	}
}

func paintDot(img *image.RGBA, x, y int, c color.NRGBA, thickness int) {
	for dy := 0; dy < thickness; dy++ {
		blend(img, x, y+dy, c)
	}
}

func blend(img *image.RGBA, x, y int, c color.NRGBA) {
	if !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	if c.A == 0 {
		return
	}
	i := img.PixOffset(x, y)
	if c.A == 255 {
		img.Pix[i+0] = c.R
		img.Pix[i+1] = c.G
		img.Pix[i+2] = c.B
		img.Pix[i+3] = 255
		return
	}
	a := float32(c.A) / 255
	inv := 1 - a
	img.Pix[i+0] = uint8(float32(c.R)*a + float32(img.Pix[i+0])*inv)
	img.Pix[i+1] = uint8(float32(c.G)*a + float32(img.Pix[i+1])*inv)
	img.Pix[i+2] = uint8(float32(c.B)*a + float32(img.Pix[i+2])*inv)
	da := float32(img.Pix[i+3]) / 255
	img.Pix[i+3] = uint8((a + da*inv) * 255)
}

func toNRGBA(c color.Color) color.NRGBA {
	switch v := c.(type) {
	case color.NRGBA:
		return v
	case *color.NRGBA:
		return *v
	case color.RGBA:
		if v.A == 255 {
			return color.NRGBA{R: v.R, G: v.G, B: v.B, A: 255}
		}
		if v.A == 0 {
			return color.NRGBA{}
		}
		f := float32(255) / float32(v.A)
		return color.NRGBA{R: uint8(float32(v.R) * f), G: uint8(float32(v.G) * f), B: uint8(float32(v.B) * f), A: v.A}
	}
	r, g, b, a := c.RGBA()
	if a == 0 {
		return color.NRGBA{}
	}
	f := float32(65535) / float32(a)
	return color.NRGBA{R: uint8(float32(r) * f / 257), G: uint8(float32(g) * f / 257), B: uint8(float32(b) * f / 257), A: uint8(a >> 8)}
}
