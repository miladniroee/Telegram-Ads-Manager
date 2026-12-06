package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Palette used across the application. Keeping the colors in one place
// makes it easy to adjust the look without touching page code.
var (
	colorBackground     = color.NRGBA{R: 0x0F, G: 0x16, B: 0x20, A: 0xFF}
	colorSurface        = color.NRGBA{R: 0x17, G: 0x21, B: 0x2C, A: 0xFF}
	colorSurfaceRaised  = color.NRGBA{R: 0x1B, G: 0x27, B: 0x33, A: 0xFF}
	colorHeader         = color.NRGBA{R: 0x14, G: 0x1E, B: 0x28, A: 0xFF}
	colorBorder         = color.NRGBA{R: 0x24, G: 0x31, B: 0x40, A: 0xFF}
	colorForeground     = color.NRGBA{R: 0xE6, G: 0xED, B: 0xF3, A: 0xFF}
	colorMuted          = color.NRGBA{R: 0x7D, G: 0x8B, B: 0x99, A: 0xFF}
	colorPrimary        = color.NRGBA{R: 0x2A, G: 0xAB, B: 0xEE, A: 0xFF}
	colorSuccess        = color.NRGBA{R: 0x3D, G: 0xD6, B: 0x8C, A: 0xFF}
	colorWarning        = color.NRGBA{R: 0xF2, G: 0xB8, B: 0x4B, A: 0xFF}
	colorDanger         = color.NRGBA{R: 0xF0, G: 0x61, B: 0x6D, A: 0xFF}
	colorAccentPurple   = color.NRGBA{R: 0xB4, G: 0x8C, B: 0xF5, A: 0xFF}
	colorAccentTeal     = color.NRGBA{R: 0x3D, G: 0xD6, B: 0xC3, A: 0xFF}
	colorPrimaryPressed = color.NRGBA{R: 0x1E, G: 0x8F, B: 0xC9, A: 0xFF}
)

// appTheme is a dark theme with a Telegram-inspired palette and softer,
// rounded controls.
type appTheme struct {
	base fyne.Theme
}

func newAppTheme() fyne.Theme {
	return &appTheme{base: theme.DefaultTheme()}
}

func (t *appTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorBackground
	case theme.ColorNameOverlayBackground:
		return colorSurface
	case theme.ColorNameButton:
		return colorSurfaceRaised
	case theme.ColorNameDisabledButton:
		return color.NRGBA{R: 0x1A, G: 0x22, B: 0x2B, A: 0xFF}
	case theme.ColorNameForeground:
		return colorForeground
	case theme.ColorNameDisabled:
		return colorMuted
	case theme.ColorNamePlaceHolder:
		return colorMuted
	case theme.ColorNamePrimary:
		return colorPrimary
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 0x06, G: 0x11, B: 0x1A, A: 0xFF}
	case theme.ColorNamePressed:
		return colorPrimaryPressed
	case theme.ColorNameHover:
		return color.NRGBA{R: 0x24, G: 0x33, B: 0x41, A: 0xFF}
	case theme.ColorNameFocus:
		return colorPrimary
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0x2A, G: 0xAB, B: 0xEE, A: 0x55}
	case theme.ColorNameSeparator:
		return colorBorder
	case theme.ColorNameHeaderBackground:
		return colorHeader
	case theme.ColorNameInputBackground:
		return colorSurfaceRaised
	case theme.ColorNameInputBorder:
		return colorBorder
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 0x35, G: 0x45, B: 0x56, A: 0xFF}
	case theme.ColorNameScrollBarBackground:
		return colorBackground
	case theme.ColorNameSuccess:
		return colorSuccess
	case theme.ColorNameWarning:
		return colorWarning
	case theme.ColorNameError:
		return colorDanger
	case theme.ColorNameForegroundOnSuccess:
		return colorBackground
	case theme.ColorNameForegroundOnWarning:
		return colorBackground
	case theme.ColorNameForegroundOnError:
		return colorBackground
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x66}
	}

	return t.base.Color(name, theme.VariantDark)
}

func (t *appTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *appTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *appTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 15
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameLineSpacing:
		return 5
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameButtonRadius:
		return 8
	case theme.SizeNameCardRadius:
		return 14
	case theme.SizeNameDialogRadius:
		return 14
	case theme.SizeNamePopupRadius:
		return 12
	case theme.SizeNameMenuRadius:
		return 12
	case theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameScrollBarRadius:
		return 6
	case theme.SizeNameSeparatorThickness:
		return 1
	}

	return t.base.Size(name)
}
