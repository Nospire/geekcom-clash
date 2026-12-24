package main

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

// The same palette and font as Geekcom Deck Tools.
var (
	cBackground = color.NRGBA{0x16, 0x18, 0x1e, 0xff}
	cSurface    = color.NRGBA{0x1f, 0x22, 0x2a, 0xff}
	cBorder     = color.NRGBA{0x2c, 0x30, 0x3a, 0xff}
	cText       = color.NRGBA{0xec, 0xef, 0xf5, 0xff}
	cMuted      = color.NRGBA{0x98, 0xa1, 0xb3, 0xff}
	cAccent     = color.NRGBA{0x0b, 0x78, 0xb8, 0xff}
	cSelected   = color.NRGBA{0x17, 0x34, 0x47, 0xff}
	cPositive   = color.NRGBA{0x4f, 0xc9, 0x8a, 0xff}
	cWarning    = color.NRGBA{0xe0, 0xa8, 0x4a, 0xff}
)

//go:embed Nunito-Regular.ttf
var nunitoRegular []byte

//go:embed Nunito-ExtraBold.ttf
var nunitoBold []byte

var (
	fontRegular = fyne.NewStaticResource("Nunito-Regular.ttf", nunitoRegular)
	fontBold    = fyne.NewStaticResource("Nunito-ExtraBold.ttf", nunitoBold)
)

type geekcomTheme struct{}

func (geekcomTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return cBackground
	case theme.ColorNameForeground, theme.ColorNameForegroundOnPrimary:
		return cText
	case theme.ColorNameButton, theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameDisabledButton:
		return cBorder
	case theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return cSurface
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder, theme.ColorNameHyperlink:
		return cMuted
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return cAccent
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}

func (geekcomTheme) Font(s fyne.TextStyle) fyne.Resource {
	switch {
	case s.Symbol || s.Monospace:
		return theme.DefaultTheme().Font(s)
	case s.Bold:
		return fontBold
	}
	return fontRegular
}

func (geekcomTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (geekcomTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 11
	case theme.SizeNameText:
		return 15
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 10
	}
	return theme.DefaultTheme().Size(n)
}

func newText(s string, c color.Color, size float32, bold bool) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	return t
}

func pad(vertical, horizontal float32, o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(vertical, vertical, horizontal, horizontal), o)
}

func card(content fyne.CanvasObject) fyne.CanvasObject {
	r := canvas.NewRectangle(cSurface)
	r.CornerRadius = 12
	r.StrokeColor = cBorder
	r.StrokeWidth = 1
	return container.NewStack(r, pad(14, 18, content))
}

// row is a card with a label on the left and a control on the right.
func row(label string, control fyne.CanvasObject) fyne.CanvasObject {
	return card(container.NewBorder(nil, nil, newText(label, cText, 15, false), container.NewCenter(control)))
}

// column is a scrolled stack of cards. The padding keeps their right border from being cut.
func column(cards ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVScroll(pad(1, 3, container.New(layout.NewCustomPaddedVBoxLayout(12), cards...)))
}
