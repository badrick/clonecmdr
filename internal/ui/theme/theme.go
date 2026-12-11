package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Theme is a Fyne theme backed by a palette. It hides hover tint and slightly
// shrinks the default text size.
type Theme struct {
	palette palette
}

// New returns the theme for mode; unknown modes resolve to DefaultMode.
func New(mode Mode) fyne.Theme {
	e, _ := find(mode)
	return Theme{palette: e.palette}
}

// Color returns the palette color, falling back to Fyne's default for the variant.
func (t Theme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	// Hide cell hover in the pairs table. Fyne has no per-widget switch, so
	// this suppresses hover tint app-wide (buttons included).
	if n == theme.ColorNameHover {
		return color.Transparent
	}
	if c, ok := t.palette.color(n); ok {
		return c
	}
	return theme.DefaultTheme().Color(n, t.palette.variant)
}

func (t Theme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t Theme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

// Size returns Fyne's default size, with body text scaled to 90% and
// separators one device pixel thick.
func (t Theme) Size(name fyne.ThemeSizeName) float32 {
	base := theme.DefaultTheme().Size(name)
	switch name {
	case theme.SizeNameText:
		return base * 0.9
	case theme.SizeNameSeparatorThickness:
		// At fractional scales a 1-unit line rounds to 1 or 2 pixels depending on its position.
		return base / canvasScale()
	}
	return base
}

// canvasScale returns the main window's scale, or 1 before it exists.
func canvasScale() float32 {
	app := fyne.CurrentApp()
	if app == nil {
		return 1
	}
	windows := app.Driver().AllWindows()
	if len(windows) == 0 {
		return 1
	}
	if scale := windows[0].Canvas().Scale(); scale > 0 {
		return scale
	}
	return 1
}
