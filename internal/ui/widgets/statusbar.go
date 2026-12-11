package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// StatusBar shows a colored state dot and a message at the bottom of the window.
type StatusBar struct {
	widget.BaseWidget
	icon     *canvas.Circle
	iconName fyne.ThemeColorName
	text     *canvas.Text
}

func NewStatusBar() *StatusBar {
	s := &StatusBar{
		icon:     canvas.NewCircle(theme.Color(theme.ColorNamePrimary)),
		iconName: theme.ColorNamePrimary,
		text:     canvas.NewText("", theme.Color(theme.ColorNameForeground)),
	}
	s.text.TextSize = theme.Size(theme.SizeNameCaptionText)
	s.ExtendBaseWidget(s)
	return s
}

func (s *StatusBar) CreateRenderer() fyne.WidgetRenderer {
	icon := container.New(layout.NewGridWrapLayout(fyne.NewSize(10, 10)), s.icon)
	statusRow := container.NewHBox(container.NewCenter(icon), container.NewCenter(s.text))
	return widget.NewSimpleRenderer(container.NewBorder(widget.NewSeparator(), nil, nil, nil, statusRow))
}

// SetStatus shows msg as informational / in progress.
func (s *StatusBar) SetStatus(msg string) { s.set(theme.ColorNamePrimary, msg) }

// SetStatusOK shows msg as succeeded.
func (s *StatusBar) SetStatusOK(msg string) { s.set(theme.ColorNameSuccess, msg) }

// SetStatusErr shows msg as failed.
func (s *StatusBar) SetStatusErr(msg string) { s.set(theme.ColorNameError, msg) }

// Refresh re-resolves the colors so they follow theme changes.
func (s *StatusBar) Refresh() {
	s.icon.FillColor = theme.Color(s.iconName)
	s.text.Color = theme.Color(theme.ColorNameForeground)
	s.text.TextSize = theme.Size(theme.SizeNameCaptionText)
	s.BaseWidget.Refresh()
}

func (s *StatusBar) set(dot fyne.ThemeColorName, msg string) {
	s.iconName = dot
	s.icon.FillColor = theme.Color(dot)
	s.icon.Refresh()
	s.text.Text = msg
	s.text.Refresh()
}
