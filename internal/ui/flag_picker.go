package ui

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/model"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui/widgets"
)

// flagInput is a badge list of rclone flags with a button that opens the flag picker.
type flagInput struct {
	badges  *widgets.Badges
	flags   []string
	mode    string
	content fyne.CanvasObject
}

func newFlagInput(onAdd func()) *flagInput {
	in := &flagInput{badges: widgets.NewBadges("No flags")}
	in.badges.OnRemoved = func(i int) {
		in.set(slices.Delete(slices.Clone(in.flags), i, i+1))
	}
	add := widget.NewButtonWithIcon("Add flag…", theme.ContentAddIcon(), onAdd)
	in.content = container.NewVBox(in.badges, container.NewHBox(add))
	return in
}

func (in *flagInput) set(flags []string) {
	in.flags = flags
	in.render()
}

func (in *flagInput) setMode(mode string) {
	in.mode = mode
	in.render()
}

func (in *flagInput) render() {
	items := make([]widgets.Badge, len(in.flags))
	for i, line := range in.flags {
		def, ok := presenter.FlagDefFor(line)
		switch {
		case !ok:
			items[i] = widgets.Badge{Text: line, Tooltip: "Not in the flag list, kept from an older version.", Warning: true}
		case !def.AllowedIn(model.Mode(in.mode)):
			items[i] = widgets.Badge{Text: line, Tooltip: fmt.Sprintf("Not available for %s. %s", in.mode, def.Description), Warning: true}
		default:
			items[i] = widgets.Badge{Text: line, Tooltip: def.Description}
		}
	}
	in.badges.SetItems(items)
}

// showFlagPicker opens a modal to choose a catalog flag and its value.
func (v *PairView) showFlagPicker(p *presenter.PairPresenter) {
	mode := v.mode.Selected
	all := p.AvailableFlags(mode, v.flags.flags)
	var selected *presenter.FlagDef

	var d *widgets.Modal
	hide := func() { d.Hide() }

	search := widgets.NewEscapeEntry()
	search.SetPlaceHolder("Search flags")
	search.OnEscape = hide
	desc := widget.NewLabel("Choose a flag.")
	desc.Wrapping = fyne.TextWrapWord
	value := widgets.NewEscapeEntry()
	value.OnEscape = hide
	value.Hide()
	choice := widget.NewSelect(nil, nil)
	choice.Hide()
	errLabel := widget.NewLabel("")
	errLabel.Importance = widget.DangerImportance
	errLabel.Wrapping = fyne.TextWrapWord

	table := widgets.NewDataTable(widgets.DataTableConfig{
		Columns: []widgets.DataTableColumn{
			{Title: "Flag", Width: 190},
			{Title: "Value", Width: 170},
			{Title: "Description", Width: 480},
		},
		SortColumn: -1,
	})
	setRows := func(defs []presenter.FlagDef) {
		rows := make([]widgets.DataRow, len(defs))
		for i, d := range defs {
			rows[i] = widgets.DataRow{Key: d.Name, Cells: []string{d.Name, d.Hint(), d.Description}}
		}
		table.SetRows(rows)
	}
	setRows(all)

	table.SetOnSelectionChanged(func(key string) {
		i := slices.IndexFunc(all, func(d presenter.FlagDef) bool { return d.Name == key })
		if i < 0 {
			return
		}
		def := all[i]
		selected = &def
		desc.SetText(def.Description)
		errLabel.SetText("")
		value.Hide()
		choice.Hide()
		switch def.Value {
		case presenter.ValueNone:
		case presenter.ValueChoice:
			choice.SetOptions(def.Options)
			choice.SetSelected(def.Default)
			choice.Show()
		default:
			value.SetPlaceHolder(def.Hint())
			value.SetText(def.Default)
			value.Show()
		}
	})
	search.OnChanged = func(q string) {
		q = strings.ToLower(strings.TrimSpace(q))
		setRows(slices.DeleteFunc(slices.Clone(all), func(d presenter.FlagDef) bool {
			return !strings.Contains(strings.ToLower(d.Name+" "+d.Description), q)
		}))
		selected = nil
		table.ClearSelection()
		desc.SetText("Choose a flag.")
		errLabel.SetText("")
		value.Hide()
		choice.Hide()
	}

	add := func() {
		if selected == nil {
			errLabel.SetText("Choose a flag.")
			return
		}
		def := *selected
		val := value.Text
		switch def.Value {
		case presenter.ValueNone:
			val = ""
		case presenter.ValueChoice:
			val = choice.Selected
		}
		line, err := p.OnAddFlag(v.flags.flags, mode, def, val)
		if err != nil {
			errLabel.SetText(err.Error())
			return
		}
		v.flags.set(append(slices.Clone(v.flags.flags), line))
		hide()
	}
	value.OnSubmitted = func(string) { add() }
	table.SetOnRowActivated(func(string) { add() })

	content := container.NewBorder(search, container.NewVBox(desc, value, choice, errLabel), nil, nil, table)
	footer := container.NewHBox(
		layout.NewSpacer(),
		widget.NewButton("Cancel", hide),
		&widget.Button{Text: "Add", Icon: theme.ContentAddIcon(), Importance: widget.HighImportance, OnTapped: add},
	)
	d = v.showDialog("Add flag", content, footer, fyne.NewSize(900, 560), hide, add)
}
