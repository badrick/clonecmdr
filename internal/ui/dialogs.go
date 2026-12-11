package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/ui/widgets"
)

// confirm asks before a destructive action; Enter confirms, Esc cancels.
func (a *App) confirm(title, msg, confirmLabel string, onYes func()) {
	var m *widgets.Modal
	hide := func() { m.Hide() }
	yes := func() {
		m.Hide()
		onYes()
	}
	footer := container.NewHBox(
		layout.NewSpacer(),
		widget.NewButton("Cancel", hide),
		&widget.Button{Text: confirmLabel, Importance: widget.DangerImportance, OnTapped: yes},
	)
	m = a.showDialog(title, widget.NewLabel(msg), footer, fyne.NewSize(420, 0), hide, yes)
}

// showError shows msg with an error icon; Enter and Esc close it.
func (a *App) showError(msg string) {
	a.showMessage("Error", msg, theme.ErrorIcon())
}

// showInfo shows msg with an info icon; Enter and Esc close it.
func (a *App) showInfo(title, msg string) {
	a.showMessage(title, msg, theme.InfoIcon())
}

func (a *App) showMessage(title, msg string, icon fyne.Resource) {
	var m *widgets.Modal
	hide := func() { m.Hide() }
	content := container.NewBorder(nil, nil, container.NewVBox(widget.NewIcon(icon)), nil, widget.NewLabel(msg))
	footer := container.NewHBox(layout.NewSpacer(), &widget.Button{Text: "OK", Importance: widget.HighImportance, OnTapped: hide})
	m = a.showDialog(title, content, footer, fyne.NewSize(420, 0), hide, hide)
}
