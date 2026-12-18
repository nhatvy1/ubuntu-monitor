package widgets

import (
	"image/color"
	"os"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	uitheme "monitor/internal/ui/theme"
)

// IconCache resolves .desktop icon files (PNG or SVG) once and reuses the bytes.
type IconCache struct {
	mu     sync.Mutex
	res    map[string]fyne.Resource
	missed map[string]bool
}

// NewIconCache returns an empty cache.
func NewIconCache() *IconCache {
	return &IconCache{res: map[string]fyne.Resource{}, missed: map[string]bool{}}
}

// Resource loads an icon file. It returns nil when the file cannot be read.
func (c *IconCache) Resource(path string) fyne.Resource {
	if path == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if r, ok := c.res[path]; ok {
		return r
	}
	if c.missed[path] {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		c.missed[path] = true
		return nil
	}
	name := path
	if i := strings.LastIndexAny(path, "/"); i >= 0 {
		name = path[i+1:]
	}
	r := fyne.NewStaticResource(name, data)
	c.res[path] = r
	return r
}

// Icon returns an 18px canvas object for the app: its real icon when available,
// otherwise a coloured tile with the first letter of the name.
func (c *IconCache) Icon(name, path string) fyne.CanvasObject {
	if r := c.Resource(path); r != nil {
		img := canvas.NewImageFromResource(r)
		img.FillMode = canvas.ImageFillContain
		img.ScaleMode = canvas.ImageScaleSmooth
		return img
	}
	return LetterTile(name)
}

var tileColors = []color.Color{
	color.NRGBA{R: 0x00, G: 0x7A, B: 0xFF, A: 0xFF},
	color.NRGBA{R: 0x34, G: 0xC7, B: 0x59, A: 0xFF},
	color.NRGBA{R: 0xFF, G: 0x9F, B: 0x0A, A: 0xFF},
	color.NRGBA{R: 0xAF, G: 0x52, B: 0xDE, A: 0xFF},
	color.NRGBA{R: 0xFF, G: 0x2D, B: 0x55, A: 0xFF},
	color.NRGBA{R: 0x5A, G: 0xC8, B: 0xFA, A: 0xFF},
}

// LetterTile renders a rounded square with the first letter of the name.
func LetterTile(name string) fyne.CanvasObject {
	runes := []rune(strings.TrimSpace(name))
	letter := "?"
	if len(runes) > 0 {
		letter = strings.ToUpper(string(runes[0]))
	}
	var h uint32 = 2166136261
	for _, r := range name {
		h ^= uint32(r)
		h *= 16777619
	}
	c := tileColors[int(h)%len(tileColors)]

	bg := canvas.NewRectangle(c)
	bg.CornerRadius = 6
	txt := canvas.NewText(letter, color.White)
	txt.TextSize = uitheme.FontIconLetter
	txt.FontSource = uitheme.InterSemiBold()
	txt.Alignment = fyne.TextAlignCenter
	return container.NewStack(bg, container.NewCenter(txt))
}

// Truncate shortens a string to fit max px, appending an ellipsis.
func Truncate(s string, max float32, size float32, style fyne.TextStyle, src fyne.Resource) string {
	if max <= 0 {
		return ""
	}
	d := fyne.CurrentApp().Driver()
	width := func(str string) float32 {
		w, _ := d.RenderedTextSize(str, size, style, src)
		return w.Width
	}
	if width(s) <= max {
		return s
	}
	r := []rune(s)
	lo, hi := 0, len(r)
	best := "…"
	for lo <= hi {
		mid := (lo + hi) / 2
		cand := string(r[:mid]) + "…"
		if width(cand) <= max {
			best = cand
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}
