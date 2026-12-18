package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	uitheme "monitor/internal/ui/theme"
)

// CardPadding is the inner padding of every card.
const CardPadding = 16

// Card is a white rounded panel with a hairline border and a soft shadow.
type Card struct {
	widget.BaseWidget

	Title    string
	Trailing fyne.CanvasObject
	Body     fyne.CanvasObject
}

// NewCard builds a card with an optional title bar and trailing accessory.
func NewCard(title string, trailing fyne.CanvasObject, body fyne.CanvasObject) *Card {
	c := &Card{Title: title, Trailing: trailing, Body: body}
	c.ExtendBaseWidget(c)
	return c
}

func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	p := uitheme.Current()

	bg := canvas.NewRectangle(p.Card)
	bg.CornerRadius = 12
	bg.StrokeColor = p.Border
	bg.StrokeWidth = 1
	bg.Shadow = canvas.Shadow{
		Color:      uitheme.Alpha(color.Black, 22),
		BlurRadius: 14,
		Offset:     fyne.NewPos(0, 3),
		Variant:    canvas.BoxShadow,
	}

	var inner fyne.CanvasObject
	if c.Title != "" || c.Trailing != nil {
		row := container.NewBorder(nil, nil, nil, c.Trailing, Title(c.Title, p.Text))
		header := container.New(&headerLayout{}, row, Divider(p.Separator))
		// Border (not VBox) so the body grows with the card: tables and core
		// lists need to fill the available height.
		inner = container.NewBorder(header, nil, nil, nil, c.Body)
	} else {
		inner = c.Body
	}

	padded := container.New(layout.NewCustomPaddedLayout(CardPadding, CardPadding, CardPadding, CardPadding), inner)
	stack := container.NewStack(bg, padded)
	return widget.NewSimpleRenderer(stack)
}

// SetBody replaces the card body (used when a tab is refreshed).
func (c *Card) SetBody(body fyne.CanvasObject) {
	c.Body = body
	c.Refresh()
}

// headerLayout lays the title row above the divider with breathing room on
// both sides. Using the theme's VBox spacing here would make headers too tall.
type headerLayout struct{}

func (l *headerLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for _, o := range objs {
		s := o.MinSize()
		if s.Width > w {
			w = s.Width
		}
		h += s.Height
	}
	return fyne.NewSize(w, h+20)
}

func (l *headerLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	row, divider := objs[0], objs[1]
	h := row.MinSize().Height
	row.Move(fyne.NewPos(0, 0))
	row.Resize(fyne.NewSize(size.Width, h))
	divider.Move(fyne.NewPos(0, h+10))
	divider.Resize(fyne.NewSize(size.Width, 1))
}

// SectionLabel returns a small uppercase-ish label used above groups.
func SectionLabel(s string) *canvas.Text {
	t := Caption(s, uitheme.Current().TextSecondary)
	return t
}

// HSpacer is an expanding horizontal spacer.
func HSpacer() fyne.CanvasObject {
	return layout.NewSpacer()
}

// VSpacer is an expanding vertical spacer.
func VSpacer() fyne.CanvasObject {
	return layout.NewSpacer()
}
