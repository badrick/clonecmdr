package ui

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui/widgets"
)

// PairView implements presenter.PairView in a dialog on the main window.
type PairView struct {
	dlg     *widgets.Modal
	content fyne.CanvasObject
	footer  fyne.CanvasObject
	// showDialog is App.showDialog, used for the dry-run output dialog.
	showDialog func(title string, content, footer fyne.CanvasObject, size fyne.Size, onEscape, onEnter func()) *widgets.Modal

	name       *widgets.EscapeEntry
	mode       *widget.Select
	source     *endpointInput
	target     *endpointInput
	flags      *widgets.EscapeEntry
	includes   *patternInput
	excludes   *patternInput
	resync     *widget.Check
	validation *widget.Label
}

func newPairView(win fyne.Window, p *presenter.PairPresenter) *PairView {
	v := &PairView{}
	v.name = widgets.NewEscapeEntry()
	v.name.OnEscape = v.cancel
	v.mode = widget.NewSelect(presenter.PairModes, p.OnModeChanged)
	v.source = newEndpointInput(win, v.cancel)
	v.target = newEndpointInput(win, v.cancel)
	v.flags = newLinesEntry("--checksum\n--transfers 8", v.cancel)
	v.includes = newPatternInput("No includes", "*.jpg", v.cancel, v.setValidation, func(s string) (string, error) {
		return p.OnAddPattern(v.includes.patterns, v.excludes.patterns, s)
	})
	v.excludes = newPatternInput("No excludes", ".cache/**", v.cancel, v.setValidation, func(s string) (string, error) {
		return p.OnAddPattern(v.excludes.patterns, v.includes.patterns, s)
	})
	v.resync = widget.NewCheck("Resync on next run (required for the first bisync run)", nil)
	v.validation = widget.NewLabel("")
	v.validation.Importance = widget.DangerImportance
	v.validation.Wrapping = fyne.TextWrapWord

	form := widget.NewForm(
		widget.NewFormItem("Name", v.name),
		widget.NewFormItem("Mode", v.mode),
		widget.NewFormItem("Source", v.source.content),
		widget.NewFormItem("Target", v.target.content),
		widget.NewFormItem("Flags", v.flags),
		widget.NewFormItem("Include", v.includes.content),
		widget.NewFormItem("Exclude", v.excludes.content),
		widget.NewFormItem("", v.resync),
	)
	buttons := container.NewHBox(
		widget.NewButtonWithIcon("Dry-run", theme.MediaPlayIcon(), func() { p.OnDryRun(v.form()) }),
		layout.NewSpacer(),
		widget.NewButton("Cancel", v.cancel),
		&widget.Button{Text: "Save", Icon: theme.DocumentSaveIcon(), Importance: widget.HighImportance, OnTapped: func() { p.OnSave(v.form()) }},
	)
	v.content = container.NewVScroll(form)
	v.footer = container.NewVBox(v.validation, buttons)
	return v
}

func (v *PairView) SetRemotes(remotes []string) {
	fyne.Do(func() {
		v.source.setRemotes(remotes)
		v.target.setRemotes(remotes)
	})
}

func (v *PairView) SetForm(f presenter.PairForm) {
	fyne.Do(func() {
		v.name.SetText(f.Name)
		v.mode.SetSelected(f.Mode)
		v.source.set(f.SourceRemote, f.SourcePath)
		v.target.set(f.TargetRemote, f.TargetPath)
		v.flags.SetText(strings.Join(f.Flags, "\n"))
		v.includes.set(f.Includes)
		v.excludes.set(f.Excludes)
		v.resync.SetChecked(f.Resync)
	})
}

func (v *PairView) SetResyncEnabled(enabled bool) {
	fyne.Do(func() {
		if enabled {
			v.resync.Enable()
		} else {
			v.resync.SetChecked(false)
			v.resync.Disable()
		}
	})
}

func (v *PairView) SetResyncChecked(checked bool) {
	fyne.Do(func() { v.resync.SetChecked(checked) })
}

func (v *PairView) ShowValidation(msg string) {
	fyne.Do(func() { v.setValidation(msg) })
}

func (v *PairView) setValidation(msg string) {
	v.validation.SetText(msg)
}

// ShowOutput opens a dialog with a fresh output view; closing it does not stop the dry-run.
func (v *PairView) ShowOutput(title string) presenter.OutputView {
	out := newOutputView()
	var d *widgets.Modal
	hide := func() { d.Hide() }
	footer := container.NewHBox(layout.NewSpacer(), widget.NewButton("Close", hide))
	d = v.showDialog(title, out.content, footer, fyne.NewSize(900, 500), hide, nil)
	return out
}

func (v *PairView) Close() {
	fyne.Do(v.dlg.Hide)
}

func (v *PairView) cancel() {
	v.dlg.Hide()
}

func (v *PairView) form() presenter.PairForm {
	return presenter.PairForm{
		Name:         v.name.Text,
		Mode:         v.mode.Selected,
		SourceRemote: v.source.remote.Selected,
		SourcePath:   v.source.path.Text,
		TargetRemote: v.target.remote.Selected,
		TargetPath:   v.target.path.Text,
		Flags:        nonEmptyLines(v.flags.Text),
		Includes:     v.includes.patterns,
		Excludes:     v.excludes.patterns,
		Resync:       v.resync.Checked,
	}
}

// endpointInput is a remote select + path entry + folder picker (local only).
type endpointInput struct {
	remote  *widget.Select
	path    *widgets.EscapeEntry
	browse  *widget.Button
	content fyne.CanvasObject
}

func newEndpointInput(win fyne.Window, onEscape func()) *endpointInput {
	e := &endpointInput{path: widgets.NewEscapeEntry()}
	e.path.OnEscape = onEscape
	e.path.SetPlaceHolder("path")
	e.browse = widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
		dialog.ShowFolderOpen(func(dir fyne.ListableURI, err error) {
			if err == nil && dir != nil {
				e.path.SetText(dir.Path())
			}
		}, win)
	})
	e.remote = widget.NewSelect(nil, func(remote string) {
		if remote == presenter.LocalRemote {
			e.browse.Enable()
		} else {
			e.browse.Disable()
		}
	})
	e.content = container.NewBorder(nil, nil, e.remote, e.browse, e.path)
	return e
}

func (e *endpointInput) setRemotes(remotes []string) {
	e.remote.SetOptions(remotes)
}

func (e *endpointInput) set(remote, path string) {
	e.remote.SetSelected(remote)
	e.path.SetText(path)
}

func newLinesEntry(placeholder string, onEscape func()) *widgets.EscapeEntry {
	e := widgets.NewMultiLineEscapeEntry()
	e.OnEscape = onEscape
	e.SetPlaceHolder(placeholder)
	e.SetMinRowsVisible(3)
	return e
}

func nonEmptyLines(text string) []string {
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// patternInput is a badge list of include/exclude patterns with an entry to add one.
type patternInput struct {
	badges   *widgets.Badges
	entry    *widgets.EscapeEntry
	patterns []string
	content  fyne.CanvasObject
}

func newPatternInput(empty, placeholder string, onEscape func(), showError func(string), add func(string) (string, error)) *patternInput {
	in := &patternInput{badges: widgets.NewBadges(empty), entry: widgets.NewEscapeEntry()}
	in.entry.OnEscape = onEscape
	in.entry.SetPlaceHolder(placeholder)
	submit := func() {
		pattern, err := add(in.entry.Text)
		if err != nil {
			showError(err.Error())
			return
		}
		showError("")
		in.entry.SetText("")
		in.set(append(slices.Clone(in.patterns), pattern))
	}
	in.entry.OnSubmitted = func(string) { submit() }
	in.badges.OnRemoved = func(i int) {
		in.set(slices.Delete(slices.Clone(in.patterns), i, i+1))
	}
	addButton := widgets.NewButton(theme.ContentAddIcon(), "Add pattern")
	addButton.OnTapped = submit
	in.content = container.NewVBox(in.badges, container.NewBorder(nil, nil, nil, addButton, in.entry))
	return in
}

func (in *patternInput) set(patterns []string) {
	in.patterns = patterns
	items := make([]widgets.Badge, len(patterns))
	for i, p := range patterns {
		items[i] = widgets.Badge{Text: p}
	}
	in.badges.SetItems(items)
}
