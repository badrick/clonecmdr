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
	shown := all
	selected := -1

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

	list := widget.NewList(
		func() int { return len(shown) },
		func() fyne.CanvasObject {
			name := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			hint := widget.NewLabel("")
			hint.Importance = widget.LowImportance
			text := widget.NewLabel("")
			text.Truncation = fyne.TextTruncateEllipsis
			return container.NewBorder(nil, nil, container.NewHBox(name, hint), nil, text)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			def := shown[id]
			row := o.(*fyne.Container)
			left := row.Objects[1].(*fyne.Container)
			left.Objects[0].(*widget.Label).SetText(def.Name)
			left.Objects[1].(*widget.Label).SetText(def.Hint())
			row.Objects[0].(*widget.Label).SetText(def.Description)
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		selected = id
		def := shown[id]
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
	}
	search.OnChanged = func(q string) {
		q = strings.ToLower(strings.TrimSpace(q))
		shown = slices.DeleteFunc(slices.Clone(all), func(d presenter.FlagDef) bool {
			return !strings.Contains(strings.ToLower(d.Name+" "+d.Description), q)
		})
		selected = -1
		list.UnselectAll()
		list.Refresh()
		desc.SetText("Choose a flag.")
		errLabel.SetText("")
		value.Hide()
		choice.Hide()
	}

	add := func() {
		if selected < 0 {
			errLabel.SetText("Choose a flag.")
			return
		}
		def := shown[selected]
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

	content := container.NewBorder(search, container.NewVBox(desc, value, choice, errLabel), nil, nil, list)
	footer := container.NewHBox(
		layout.NewSpacer(),
		widget.NewButton("Cancel", hide),
		&widget.Button{Text: "Add", Icon: theme.ContentAddIcon(), Importance: widget.HighImportance, OnTapped: add},
	)
	d = v.showDialog("Add flag", content, footer, fyne.NewSize(700, 520), hide, add)
}
