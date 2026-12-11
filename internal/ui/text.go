package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// themedText is a canvas.Text that follows theme changes.
type themedText struct {
	widget.BaseWidget
	text  *canvas.Text
	color fyne.ThemeColorName
}

func newText(text string, color fyne.ThemeColorName, bold bool) *themedText {
	t := &themedText{text: canvas.NewText(text, theme.Color(color)), color: color}
	t.text.TextStyle.Bold = bold
	t.ExtendBaseWidget(t)
	return t
}

func (t *themedText) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.text)
}

func (t *themedText) Refresh() {
	t.text.Color = theme.Color(t.color)
	t.text.TextSize = theme.TextSize()
	t.BaseWidget.Refresh()
}

func newGap() fyne.CanvasObject {
	gap := canvas.NewRectangle(nil)
	gap.SetMinSize(fyne.NewSize(0, theme.InnerPadding()))
	return gap
}
