package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

// shortcut binds keys to an action and lists it in the help & settings dialog.
// A nil run only documents a key that another widget handles.
type shortcut struct {
	section  string
	keys     string
	action   string
	names    []fyne.KeyName
	modifier fyne.KeyModifier
	run      func()
}

func (a *App) shortcuts() []shortcut {
	v := a.mainView
	action := func(i int) func() { return func() { v.runAction(i) } }
	return []shortcut{
		{section: "General", keys: "F1", action: "Help & settings", names: []fyne.KeyName{fyne.KeyF1}, run: a.presenter.OnSettings},
		{section: "General", keys: "Ctrl+N", action: "Add pair", names: []fyne.KeyName{fyne.KeyN}, modifier: fyne.KeyModifierControl, run: a.presenter.OnAdd},
		{section: "Pairs", keys: "↑", action: "Move selection up", names: []fyne.KeyName{fyne.KeyUp}, run: func() { v.table.MoveSelection(-1) }},
		{section: "Pairs", keys: "↓", action: "Move selection down", names: []fyne.KeyName{fyne.KeyDown}, run: func() { v.table.MoveSelection(1) }},
		{section: "Pairs", keys: "Enter / E", action: "Edit selected pair", names: []fyne.KeyName{fyne.KeyReturn, fyne.KeyEnter, fyne.KeyE}, run: action(actionEdit)},
		{section: "Pairs", keys: "D", action: "Dry-run selected pair", names: []fyne.KeyName{fyne.KeyD}, run: action(actionDryRun)},
		{section: "Pairs", keys: "R", action: "Run selected pair", names: []fyne.KeyName{fyne.KeyR}, run: action(actionRun)},
		{section: "Pairs", keys: "L", action: "Logs of selected pair", names: []fyne.KeyName{fyne.KeyL}, run: action(actionLogs)},
		{section: "Pairs", keys: "S", action: "Schedule of selected pair", names: []fyne.KeyName{fyne.KeyS}, run: action(actionSchedule)},
		{section: "Pairs", keys: "Delete", action: "Delete selected pair", names: []fyne.KeyName{fyne.KeyDelete}, run: action(actionDelete)},
		{section: "Tabs", keys: "Ctrl+W", action: "Close active tab", names: []fyne.KeyName{fyne.KeyW}, modifier: fyne.KeyModifierControl, run: v.tabs.CloseSelected},
		{section: "Dialogs", keys: "Esc", action: "Cancel dialog"},
	}
}

// registerShortcuts binds the shortcuts on the main window; window keys are ignored while a dialog is open,
// except Esc and Enter, which cancel or confirm it.
func (a *App) registerShortcuts() {
	c := a.win.Canvas()
	noDialog := func() bool { return c.Overlays().Top() == nil }
	keys := map[fyne.KeyName]func(){}
	for _, s := range a.shortcutList {
		for _, name := range s.names {
			switch {
			case s.run == nil:
			case s.modifier != 0:
				c.AddShortcut(&desktop.CustomShortcut{KeyName: name, Modifier: s.modifier}, func(fyne.Shortcut) {
					if noDialog() {
						s.run()
					}
				})
			default:
				keys[name] = s.run
			}
		}
	}
	c.SetOnTypedKey(func(e *fyne.KeyEvent) {
		if !noDialog() {
			switch {
			case e.Name == fyne.KeyEscape && a.onEscape != nil:
				a.onEscape()
			case (e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter) && a.onEnter != nil:
				a.onEnter()
			}
			return
		}
		if run, ok := keys[e.Name]; ok {
			run()
		}
	})
	a.mainView.table.SetOnTypedKey(func(e *fyne.KeyEvent) bool {
		run, ok := keys[e.Name]
		if ok {
			run()
		}
		return ok
	})
}

// shortcutGrid lists the shortcuts in two columns, repeating the section title where a column starts mid-section.
func shortcutGrid(shortcuts []shortcut) fyne.CanvasObject {
	half := (len(shortcuts) + 1) / 2
	return container.NewHBox(
		shortcutColumn(shortcuts[:half]),
		container.New(layout.NewCustomPaddedLayout(0, 0, 4*theme.InnerPadding(), 0), shortcutColumn(shortcuts[half:])),
	)
}

// shortcutColumn uses plain texts instead of labels, so rows have no label padding.
func shortcutColumn(shortcuts []shortcut) fyne.CanvasObject {
	keys := container.NewVBox()
	actions := container.NewVBox()
	section := ""
	for _, s := range shortcuts {
		if s.section != section {
			if section != "" {
				keys.Add(newGap())
				actions.Add(newGap())
			}
			section = s.section
			keys.Add(newText(section, theme.ColorNamePrimary, true))
			actions.Add(newText(" ", theme.ColorNameForeground, false))
		}
		keys.Add(newText(s.keys, theme.ColorNameForeground, true))
		actions.Add(newText(s.action, theme.ColorNameForeground, false))
	}
	return container.NewHBox(
		container.New(layout.NewCustomPaddedLayout(0, 0, 0, theme.InnerPadding()), keys),
		actions,
	)
}
