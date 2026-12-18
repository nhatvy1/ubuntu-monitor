package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Cupertino implements fyne.Theme using the design tokens in this package.
type Cupertino struct{}

// New returns the application theme.
func New() Cupertino { return Cupertino{} }

// Color maps the Fyne semantic names onto our palette.
func (Cupertino) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := Light
	if variant == theme.VariantDark {
		p = Dark
	}
	switch name {
	case theme.ColorNameBackground:
		return p.Window
	case theme.ColorNameButton:
		return p.Card
	case theme.ColorNameDisabledButton:
		return p.Control
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return p.TextSecondary
	case theme.ColorNameError:
		return p.Red
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNameForegroundOnPrimary:
		return color.White
	case theme.ColorNameForegroundOnError:
		return color.White
	case theme.ColorNameForegroundOnSuccess:
		return color.White
	case theme.ColorNameForegroundOnWarning:
		return color.White
	case theme.ColorNameHover:
		return p.Control
	case theme.ColorNameHeaderBackground:
		return p.Titlebar
	case theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return p.Border
	case theme.ColorNameInputBackground:
		return p.Input
	case theme.ColorNameInputBorder:
		return p.BorderStrong
	case theme.ColorNameMenuBackground:
		return p.Menu
	case theme.ColorNameOverlayBackground:
		return Alpha(color.Black, 24)
	case theme.ColorNamePressed:
		return Alpha(p.Text, 26)
	case theme.ColorNameScrollBar:
		return Alpha(p.Text, 90)
	case theme.ColorNameScrollBarBackground:
		return Alpha(p.Text, 12)
	case theme.ColorNameSeparator:
		return p.Border
	case theme.ColorNameShadow:
		return Alpha(color.Black, 40)
	case theme.ColorNameSuccess:
		return p.Green
	case theme.ColorNameWarning:
		return p.Orange
	case theme.ColorNamePrimary:
		return p.Blue
	case theme.ColorNameHyperlink:
		return p.Blue
	case theme.ColorNameFocus:
		return Alpha(p.Blue, 60)
	case theme.ColorNameSelection:
		return Alpha(p.Blue, 55)
	}
	return theme.DefaultTheme().Color(name, variant)
}

// Font embeds Inter and falls back to the default theme for monospace text.
func (Cupertino) Font(style fyne.TextStyle) fyne.Resource {
	if style.Monospace {
		return theme.DefaultTheme().Font(style)
	}
	switch {
	case style.Bold && style.Italic:
		return interSemiBold
	case style.Bold:
		return interSemiBold
	case style.Italic:
		return interItalic
	}
	return interRegular
}

// Icon uses the standard icon set.
func (Cupertino) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

// Size tunes the default metrics to the 14px / 10px Cupertino scale.
func (Cupertino) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return ThemeTextSize
	case theme.SizeNameCaptionText:
		return ThemeCaptionTextSize
	case theme.SizeNameSubHeadingText:
		return ThemeSubheadingSize
	case theme.SizeNameHeadingText:
		return ThemeHeadingSize
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameLineSpacing:
		return 4
	case theme.SizeNameInputRadius:
		return ThemeInputRadius
	case theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameButtonRadius:
		return 7
	case theme.SizeNameCardRadius:
		return 12
	case theme.SizeNamePopupRadius, theme.SizeNameMenuRadius:
		return 14
	case theme.SizeNameDialogRadius:
		return 14
	case theme.SizeNameInnerWindowRadius:
		return 12
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInlineIcon:
		return 18
	case theme.SizeNameScrollBar:
		return 12
	case theme.SizeNameScrollBarSmall:
		return 5
	case theme.SizeNameInputBorder:
		return 1
	}
	return theme.DefaultTheme().Size(name)
}
