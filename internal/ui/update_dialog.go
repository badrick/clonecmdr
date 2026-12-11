package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/ui/widgets"
)

// showUpdate offers to install version with its Markdown release notes; Enter updates, Esc cancels.
func (a *App) showUpdate(version, notes string, onUpdate func()) {
	var m *widgets.Modal
	hide := func() { m.Hide() }
	update := func() {
		m.Hide()
		onUpdate()
	}
	msg := widget.NewLabel(fmt.Sprintf("clonecmdr %s is available (current: %s).\nDownload it and restart clonecmdr?", version, a.version))
	var content fyne.CanvasObject = msg
	if notes != "" {
		text := widget.NewRichTextFromMarkdown(notes)
		text.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(text)
		scroll.SetMinSize(fyne.NewSize(600, 300))
		content = container.NewBorder(msg, nil, nil, nil, scroll)
	}
	footer := container.NewHBox(
		layout.NewSpacer(),
		widget.NewButton("Cancel", hide),
		&widget.Button{Text: "Update", Importance: widget.HighImportance, OnTapped: update},
	)
	m = a.showDialog("Update available", content, footer, fyne.NewSize(640, 0), hide, update)
}
