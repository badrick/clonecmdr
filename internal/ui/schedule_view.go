package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui/widgets"
)

const cronHint = `Format: minute hour day-of-month month day-of-week
0 2 * * *      daily at 02:00
*/30 * * * *   every 30 minutes
0 3 * * 1-5    weekdays at 03:00
@daily, @hourly also work`

// ScheduleView implements presenter.ScheduleView in a dialog on the main window.
type ScheduleView struct {
	dlg     *widgets.Modal
	content fyne.CanvasObject
	footer  fyne.CanvasObject
	enabled *widget.Check
	cron    *widgets.EscapeEntry
	preview *widget.Label
}

func newScheduleView(p *presenter.SchedulePresenter) *ScheduleView {
	v := &ScheduleView{cron: widgets.NewEscapeEntry(), preview: widget.NewLabel("")}
	v.cron.OnEscape = v.cancel
	changed := func() { p.OnChanged(v.form()) }
	v.enabled = widget.NewCheck("Enabled", func(bool) { changed() })
	v.cron.OnChanged = func(string) { changed() }
	hint := widget.NewLabelWithStyle(cronHint, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	hint.Importance = widget.LowImportance

	form := widget.NewForm(
		widget.NewFormItem("", v.enabled),
		widget.NewFormItem("Cron", v.cron),
	)
	v.footer = container.NewHBox(
		layout.NewSpacer(),
		widget.NewButton("Cancel", v.cancel),
		&widget.Button{Text: "Save", Icon: theme.DocumentSaveIcon(), Importance: widget.HighImportance, OnTapped: func() {
			p.OnSave(v.form())
		}},
	)
	v.content = container.NewBorder(container.NewVBox(form, hint), nil, nil, nil, container.NewVScroll(v.preview))
	return v
}

func (v *ScheduleView) SetForm(f presenter.ScheduleForm) {
	fyne.Do(func() {
		v.enabled.SetChecked(f.Enabled)
		v.cron.SetText(f.Cron)
	})
}

func (v *ScheduleView) ShowPreview(lines []string) {
	fyne.Do(func() { v.preview.SetText(strings.Join(lines, "\n")) })
}

func (v *ScheduleView) Close() {
	fyne.Do(v.dlg.Hide)
}

func (v *ScheduleView) cancel() {
	v.dlg.Hide()
}

func (v *ScheduleView) form() presenter.ScheduleForm {
	return presenter.ScheduleForm{Cron: v.cron.Text, Enabled: v.enabled.Checked}
}
