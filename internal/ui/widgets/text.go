package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	uitheme "monitor/internal/ui/theme"
)

// Text creates a single-line canvas text with an explicit weight.
func Text(s string, size float32, bold bool, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	if bold {
		t.FontSource = uitheme.InterSemiBold()
	} else {
		t.FontSource = uitheme.InterRegular()
	}
	return t
}

// Medium creates body text using the Inter Medium face (weight 500).
func Medium(s string, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = uitheme.FontBody
	t.FontSource = uitheme.InterMedium()
	return t
}

// Body creates regular body text.
func Body(s string, col color.Color) *canvas.Text {
	return Text(s, uitheme.FontBody, false, col)
}

// Caption creates secondary-weight label text.
func Caption(s string, col color.Color) *canvas.Text {
	return Text(s, uitheme.FontCaption, false, col)
}

// Mono creates tabular/monospace text used for metric values.
func Mono(s string, size float32, bold bool, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Monospace: true, Bold: bold}
	return t
}

// Title creates the semibold card title.
func Title(s string, col color.Color) *canvas.Text {
	return Text(s, uitheme.FontTitle, true, col)
}

// Divider returns a 1px separator line.
func Divider(col color.Color) *canvas.Rectangle {
	r := canvas.NewRectangle(col)
	r.SetMinSize(fyne.NewSize(0, 1))
	return r
}
