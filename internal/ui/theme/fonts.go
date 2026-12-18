package theme

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

var (
	//go:embed fonts/Inter-Regular.ttf
	interRegularData []byte
	//go:embed fonts/Inter-Medium.ttf
	interMediumData []byte
	//go:embed fonts/Inter-SemiBold.ttf
	interSemiBoldData []byte
	//go:embed fonts/Inter-Italic.ttf
	interItalicData []byte

	interRegular  = fyne.NewStaticResource("Inter-Regular.ttf", interRegularData)
	interMedium   = fyne.NewStaticResource("Inter-Medium.ttf", interMediumData)
	interSemiBold = fyne.NewStaticResource("Inter-SemiBold.ttf", interSemiBoldData)
	interItalic   = fyne.NewStaticResource("Inter-Italic.ttf", interItalicData)
)

// InterRegular is the default UI face (weight 400).
func InterRegular() fyne.Resource { return interRegular }

// InterMedium is used for row content and tab labels (weight 500).
func InterMedium() fyne.Resource { return interMedium }

// InterSemiBold is used for titles and stat numbers (weight 600).
func InterSemiBold() fyne.Resource { return interSemiBold }
