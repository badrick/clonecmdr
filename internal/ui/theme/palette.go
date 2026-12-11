package theme

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// palette is the color set for one theme. A zero (fully transparent) field is
// unset and falls through to Fyne's default for the variant.
type palette struct {
	variant     fyne.ThemeVariant
	background  color.NRGBA
	input       color.NRGBA
	inputBorder color.NRGBA // also drives separator / scrollbar unless overridden
	separator   color.NRGBA
	foreground  color.NRGBA // disabled text derives from it
	primary     color.NRGBA // also drives focus / hyperlink; selection / pressed derive from it
	button      color.NRGBA // also drives disabled buttons
	header      color.NRGBA
	success     color.NRGBA
	warning     color.NRGBA
	errorColor  color.NRGBA
}

func (p palette) color(n fyne.ThemeColorName) (color.Color, bool) {
	switch n {
	case theme.ColorNameBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return pick(p.background)
	case theme.ColorNameInputBackground:
		return pick(p.input)
	case theme.ColorNameInputBorder:
		return pick(p.inputBorder)
	case theme.ColorNameSeparator, theme.ColorNameScrollBar:
		return pick(p.separator, p.inputBorder)
	case theme.ColorNameForeground:
		return pick(p.foreground)
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus:
		return pick(p.primary)
	case theme.ColorNameSelection:
		return pick(withAlpha(p.primary, 0x66))
	case theme.ColorNamePressed:
		return pick(withAlpha(p.primary, 0x44))
	case theme.ColorNameButton:
		return pick(p.button)
	case theme.ColorNameHeaderBackground:
		return pick(p.header)
	case theme.ColorNameSuccess:
		return pick(p.success)
	case theme.ColorNameWarning:
		return pick(p.warning)
	case theme.ColorNameError:
		return pick(p.errorColor)
	// Fyne's defaults ignore the palette: on-primary is always white and
	// disabled text is a fixed gray that vanishes on some backgrounds.
	case theme.ColorNameForegroundOnPrimary:
		return contrastText(p.primary)
	case theme.ColorNameForegroundOnSuccess:
		return contrastText(p.success)
	case theme.ColorNameForegroundOnWarning:
		return contrastText(p.warning)
	case theme.ColorNameForegroundOnError:
		return contrastText(p.errorColor)
	case theme.ColorNameDisabled:
		return pick(withAlpha(p.foreground, 0x66))
	case theme.ColorNameDisabledButton:
		return pick(p.button)
	}
	return nil, false
}

// pick returns the first set color among candidates.
func pick(candidates ...color.NRGBA) (color.Color, bool) {
	for _, c := range candidates {
		if c.A != 0 {
			return c, true
		}
	}
	return nil, false
}

// hex builds an opaque color from a 0xRRGGBB literal.
func hex(rgb uint32) color.NRGBA {
	return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xff}
}

// contrastText returns near-black or white, whichever reads better on bg.
func contrastText(bg color.NRGBA) (color.Color, bool) {
	if bg.A == 0 {
		return nil, false
	}
	// 0.179 is the luminance where black and white have equal contrast.
	if luminance(bg) > 0.179 {
		return hex(0x171718), true
	}
	return hex(0xffffff), true
}

// luminance returns the WCAG relative luminance of c.
func luminance(c color.NRGBA) float64 {
	linear := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// withAlpha returns c with its alpha replaced, keeping unset colors unset.
func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	if c.A == 0 {
		return c
	}
	c.A = a
	return c
}
