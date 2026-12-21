package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/assets"
	"clonecmdr/internal/presenter"
	apptheme "clonecmdr/internal/ui/theme"
	"clonecmdr/internal/ui/widgets"
)

const tagline = "Syncing your files while you sleep, so you can lose them in two places."

// SettingsView implements presenter.SettingsView in the help & settings dialog on the main window.
type SettingsView struct {
	dlg        *widgets.Modal
	presenter  *presenter.SettingsPresenter
	content    fyne.CanvasObject
	footer     fyne.CanvasObject
	theme      *widget.Select
	scale      *widget.Select
	retention  *widgets.EscapeEntry
	updates    *widget.Check
	validation *widget.Label
}

func newSettingsView(p *presenter.SettingsPresenter, version string, shortcuts []shortcut) *SettingsView {
	v := &SettingsView{presenter: p, retention: widgets.NewEscapeEntry(), updates: widget.NewCheck("Check for updates at startup", nil), validation: widget.NewLabel("")}
	v.theme = widget.NewSelect(apptheme.Labels(), func(label string) {
		applyTheme(string(apptheme.ModeFromLabel(label)))
	})
	v.scale = widget.NewSelect(scaleLabels(), func(label string) {
		applyScale(scaleFromLabel(label))
	})
	v.retention.OnEscape = v.cancel
	v.validation.Importance = widget.DangerImportance
	v.validation.Wrapping = fyne.TextWrapWord
	form := widget.NewForm(
		widget.NewFormItem("Theme", v.theme),
		widget.NewFormItem("Scale", v.scale),
		widget.NewFormItem("Logs kept per pair", v.retention),
		widget.NewFormItem("Updates", v.updates),
	)
	form.Items[1].HintText = "on top of the system scaling"
	form.Items[2].HintText = "0 = keep all"
	v.footer = container.NewHBox(
		widget.NewButtonWithIcon("Open config folder", theme.FolderOpenIcon(), p.OnOpenConfigFolder),
		widget.NewButtonWithIcon("Check for updates", theme.DownloadIcon(), p.OnCheckUpdate),
		layout.NewSpacer(),
		widget.NewButton("Cancel", v.cancel),
		&widget.Button{Text: "Save", Icon: theme.DocumentSaveIcon(), Importance: widget.HighImportance, OnTapped: func() {
			p.OnSave(presenter.SettingsForm{LogRetention: v.retention.Text, Theme: string(apptheme.ModeFromLabel(v.theme.Selected)), CheckUpdates: v.updates.Checked, Scale: scaleFromLabel(v.scale.Selected)})
		}},
	)
	icon := canvas.NewImageFromResource(assets.Icon)
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSize(48, 48))
	title := widget.NewLabelWithStyle("clonecmdr "+version, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	v.content = container.NewVBox(
		container.NewHBox(icon, container.NewVBox(title, widget.NewLabel(tagline))),
		widget.NewSeparator(),
		shortcutGrid(shortcuts),
		newGap(),
		widget.NewSeparator(),
		form, v.validation,
	)
	return v
}

func (v *SettingsView) SetForm(f presenter.SettingsForm) {
	fyne.Do(func() {
		v.theme.SetSelected(apptheme.Label(apptheme.Parse(f.Theme)))
		v.scale.SetSelected(scaleLabel(f.Scale))
		v.retention.SetText(f.LogRetention)
		v.updates.SetChecked(f.CheckUpdates)
	})
}

func (v *SettingsView) ShowValidation(msg string) {
	fyne.Do(func() { v.validation.SetText(msg) })
}

func (v *SettingsView) OpenFolder(path string) error {
	u, err := url.Parse(storage.NewFileURI(path).String())
	if err != nil {
		return err
	}
	return fyne.CurrentApp().OpenURL(u)
}

func (v *SettingsView) ApplyTheme(mode string) {
	fyne.Do(func() { applyTheme(mode) })
}

func (v *SettingsView) ApplyScale(percent int) {
	fyne.Do(func() { applyScale(percent) })
}

func (v *SettingsView) Close() {
	fyne.Do(v.dlg.Hide)
}

func (v *SettingsView) cancel() {
	v.presenter.OnCancel()
}

func applyTheme(mode string) {
	fyne.CurrentApp().Settings().SetTheme(apptheme.New(apptheme.Parse(mode)))
}
