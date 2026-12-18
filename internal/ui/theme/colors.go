// Package theme implements the look for the Activity Monitor.
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// Palette is the set of design tokens used by the custom widgets.
// Two instances exist: Light and Dark.
type Palette struct {
	Window        color.Color // window background (quick view)
	Titlebar      color.Color // header / footer strip background
	Card          color.Color // table / card background
	Panel         color.Color // bottom summary panel background
	TableHeader   color.Color // table column header strip
	Control       color.Color // hover / disabled control background
	SegmentTrack  color.Color // segmented control track background
	SegmentActive color.Color // active segmented tab (thumb) background
	SegmentBorder color.Color // segmented control / thumb border
	Menu          color.Color // tray popup / menu background
	Input         color.Color // text field background
	Border        color.Color // hairline borders / dividers
	BorderStrong  color.Color // header & panel borders, search field border
	Separator     color.Color // row dividers
	GridLine      color.Color // chart grid

	Text          color.Color
	TextSecondary color.Color
	TextTertiary  color.Color

	Blue         color.Color // CPU / user / actions
	BlueSelected color.Color // legacy selected row colour
	SelectedRow  color.Color // selected table row background
	Red          color.Color // System CPU / active tab accent
	Green        color.Color // legacy memory accent
	Storage      color.Color // disk storage bar
	Purple       color.Color // memory accent
	Orange       color.Color // disk / swap
	Yellow       color.Color

	HoverRow color.Color
}

// Light is the palette derived from ui/design.html.
var Light = Palette{
	Window:        hex("#F2F2F7"),
	Titlebar:      hex("#E9EAED"),
	Card:          hex("#FFFFFF"),
	Panel:         hex("#F6F7F8"),
	TableHeader:   hex("#F1F2F4"),
	Control:       hex("#F1F2F4"),
	SegmentTrack:  hex("#E6E8EC"),
	SegmentActive: hex("#FFFFFF"),
	SegmentBorder: hex("#D6D9DF"),
	Menu:          hex("#F6F7F8"),
	Input:         hex("#FFFFFF"),
	Border:        hex("#E1E3E6"),
	BorderStrong:  hex("#D0D3D8"),
	Separator:     hex("#ECEEF0"),
	GridLine:      hex("#E4E7EB"),

	Text:          hex("#1F2328"),
	TextSecondary: hex("#4A5159"),
	TextTertiary:  hex("#6B7280"),

	Blue:         hex("#1C5FB0"),
	BlueSelected: hex("#0066D6"),
	SelectedRow:  hex("#FBE6DD"),
	Red:          hex("#C34113"),
	Green:        hex("#34C759"),
	Storage:      hex("#1A7F43"),
	Purple:       hex("#7A3FB5"),
	Orange:       hex("#FF9F0A"),
	Yellow:       hex("#FEBC2E"),

	HoverRow: hex("#F1F2F4"),
}

// Dark is the dark-mode counterpart.
var Dark = Palette{
	Window:        hex("#1C1C1E"),
	Titlebar:      hex("#242426"),
	Card:          hex("#2C2C2E"),
	Panel:         hex("#232325"),
	TableHeader:   hex("#333336"),
	Control:       hex("#3A3A3C"),
	SegmentTrack:  hex("#1F1F21"),
	SegmentActive: hex("#4A4A4E"),
	SegmentBorder: hex("#4A4A4E"),
	Menu:          hex("#2C2C2E"),
	Input:         hex("#3A3A3C"),
	Border:        hex("#3A3A3C"),
	BorderStrong:  hex("#48484A"),
	Separator:     hex("#38383A"),
	GridLine:      hex("#3A3A3C"),

	Text:          hex("#F5F5F7"),
	TextSecondary: hex("#B0B0B6"),
	TextTertiary:  hex("#8E8E93"),

	Blue:         hex("#4C9AFF"),
	BlueSelected: hex("#0066D6"),
	SelectedRow:  hex("#5A3022"),
	Red:          hex("#FF6B3D"),
	Green:        hex("#30D158"),
	Storage:      hex("#30D158"),
	Purple:       hex("#BF5AF2"),
	Orange:       hex("#FF9F0A"),
	Yellow:       hex("#FEBC2E"),

	HoverRow: hex("#3A3A3C"),
}

// IsDark reports whether the application is currently rendering the dark variant.
func IsDark() bool {
	if fyne.CurrentApp() == nil {
		return false
	}
	return fyne.CurrentApp().Settings().ThemeVariant() == fynetheme.VariantDark
}

// Current returns the palette matching the active theme variant.
func Current() Palette {
	if IsDark() {
		return Dark
	}
	return Light
}

func hex(s string) color.NRGBA {
	if len(s) != 7 || s[0] != '#' {
		return color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	}
	v := func(i int) uint8 {
		d := func(c byte) uint8 {
			switch {
			case c >= '0' && c <= '9':
				return c - '0'
			case c >= 'a' && c <= 'f':
				return c - 'a' + 10
			case c >= 'A' && c <= 'F':
				return c - 'A' + 10
			}
			return 0
		}
		return d(s[i])<<4 | d(s[i+1])
	}
	return color.NRGBA{R: v(1), G: v(3), B: v(5), A: 255}
}

// Alpha returns the color with the alpha channel replaced.
func Alpha(c color.Color, a uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: a}
}
