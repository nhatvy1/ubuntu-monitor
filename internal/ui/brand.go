package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"fyne.io/fyne/v2"
)

const appIconSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">
  <rect x="2" y="2" width="60" height="60" rx="14" fill="#007AFF"/>
  <rect x="16" y="34" width="6" height="16" rx="3" fill="#FFFFFF"/>
  <rect x="29" y="20" width="6" height="30" rx="3" fill="#FFFFFF"/>
  <rect x="42" y="28" width="6" height="22" rx="3" fill="#FFFFFF"/>
</svg>`

var (
	appIconOnce sync.Once
	appIconRes  fyne.Resource
)

// AppIcon is the window / launcher icon (SVG so it stays crisp).
func AppIcon() fyne.Resource {
	appIconOnce.Do(func() {
		appIconRes = fyne.NewStaticResource("activity-monitor.svg", []byte(appIconSVG))
	})
	return appIconRes
}

var trayCache = struct {
	sync.Mutex
	icons map[int]fyne.Resource
}{icons: map[int]fyne.Resource{}}

// TrayIcon renders a circular gauge with the CPU percentage. Results are
// cached per rounded percent so the 1 Hz refresh stays cheap.
func TrayIcon(percent float64) fyne.Resource {
	pct := int(math.Round(percent))
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}

	trayCache.Lock()
	defer trayCache.Unlock()
	if r, ok := trayCache.icons[pct]; ok {
		return r
	}
	r := renderTrayIcon(pct)
	trayCache.icons[pct] = r
	return r
}

func renderTrayIcon(pct int) fyne.Resource {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	const cx, cy = 16.0, 16.0
	const radius = 11.5
	const thickness = 3.6

	blue := color.NRGBA{R: 0x00, G: 0x7A, B: 0xFF, A: 0xFF}
	track := color.NRGBA{R: 0x9A, G: 0x9A, B: 0x9F, A: 0x8C}
	progress := float64(pct) / 100

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			d := math.Hypot(dx, dy)
			outer, inner := radius+thickness/2, radius-thickness/2
			if d < inner || d > outer {
				continue
			}
			// Anti-alias the ring edges a little.
			alpha := 1.0
			if d-inner < 0.6 {
				alpha = (d - inner) / 0.6
			}
			if outer-d < 0.6 {
				alpha = math.Min(alpha, (outer-d)/0.6)
			}
			angle := math.Atan2(dy, dx) + math.Pi/2
			if angle < 0 {
				angle += 2 * math.Pi
			}
			t := angle / (2 * math.Pi)
			c := track
			if t <= progress {
				c = blue
			}
			c.A = uint8(float64(c.A) * alpha)
			img.Set(x, y, c)
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return fyne.NewStaticResource("tray.png", nil)
	}
	return fyne.NewStaticResource("tray.png", buf.Bytes())
}
