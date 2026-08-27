// cmd/gui/theme.go
package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// noduspadTheme mirrors the exact color tokens from NativeStreamDeck's
// src/theme/glass.ts (darkColor/lightColor) — copied verbatim, not
// approximated, so the desktop GUI visually matches the mobile app.
type noduspadTheme struct{}

func (noduspadTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	dark := variant == theme.VariantDark
	switch name {
	case theme.ColorNameBackground:
		if dark {
			return color.NRGBA{R: 0x0c, G: 0x0c, B: 0x16, A: 0xff}
		}
		return color.NRGBA{R: 0xe1, G: 0xe4, B: 0xef, A: 0xff}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 0x3a, G: 0x7b, B: 0xfd, A: 0xff} // accent, same both modes
	case theme.ColorNameForeground:
		if dark {
			return color.NRGBA{R: 0xf4, G: 0xf5, B: 0xf9, A: 0xff}
		}
		return color.NRGBA{R: 0x16, G: 0x17, B: 0x1d, A: 0xff}
	case theme.ColorNameError:
		if dark {
			return color.NRGBA{R: 0xff, G: 0x6b, B: 0x6b, A: 0xff}
		}
		return color.NRGBA{R: 0xd9, G: 0x53, B: 0x4f, A: 0xff}
	case theme.ColorNameInputBackground:
		if dark {
			return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0d} // rgba(255,255,255,0.05)
		}
		return color.NRGBA{R: 0x14, G: 0x14, B: 0x23, A: 0x09} // rgba(20,20,35,0.035)
	case theme.ColorNameInputBorder:
		if dark {
			return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x1f} // rgba(255,255,255,0.12)
		}
		return color.NRGBA{R: 0x14, G: 0x14, B: 0x23, A: 0x1f} // rgba(20,20,35,0.12)
	case theme.ColorNamePlaceHolder:
		// Spec's text-secondary tokens (#b7bccb dark / #4c505c light).
		// ColorNamePlaceHolder is Fyne's closest match for "muted/secondary
		// text" — unlike ColorNameDisabled, it isn't tied to a
		// non-interactive widget state.
		if dark {
			return color.NRGBA{R: 0xb7, G: 0xbc, B: 0xcb, A: 0xff}
		}
		return color.NRGBA{R: 0x4c, G: 0x50, B: 0x5c, A: 0xff}
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

func (noduspadTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (noduspadTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (noduspadTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
