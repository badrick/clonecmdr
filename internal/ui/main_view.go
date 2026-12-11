package ui

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/model"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui/widgets"
)

var pairColumns = []widgets.DataTableColumn{
	{Title: "Name", Width: 160, Sortable: true},
	{Title: "Mode", Width: 70, Sortable: true},
	{Title: "Source", Width: 220, Sortable: true},
	{Title: "Target", Width: 220, Sortable: true},
	{Title: "Schedule", Width: 120, Sortable: true},
	{Title: "Next run", Width: 150, Sortable: true},
	{Title: "Last run", Width: 170, Sortable: true, Icon: true},
	{Title: "Last type", Width: 80, Sortable: true},
	{Title: "Last trigger", Width: 100, Sortable: true},
}

// Indexes into MainView.actions.
const (
	actionDryRun = iota
	actionRun
	actionLogs
	actionSchedule
	actionEdit
	actionDelete
)

// MainView implements presenter.MainView; all methods are safe to call from any goroutine.
type MainView struct {
	win fyne.Window

	items    map[string]presenter.PairItem // by ID; only touched on the UI thread
	rcloneOK bool
	actions  []widgets.ActionSpec
	table    *StatusTable
	tabs     *widgets.TabContainer
	split    *container.Split
	empty    *widget.Label
	rclone   *widget.Label
	status   *widgets.StatusBar
	content  fyne.CanvasObject
	// App.showError, App.showInfo, App.confirm and App.showUpdate
	showError  func(msg string)
	showInfo   func(title, msg string)
	confirm    func(title, msg, confirmLabel string, onYes func())
	showUpdate func(version, notes string, onUpdate func())
}

func newMainView(win fyne.Window, p *presenter.MainPresenter) *MainView {
	v := &MainView{win: win, items: map[string]presenter.PairItem{}}
	v.rclone = widget.NewLabel("checking...")
	v.empty = widget.NewLabel("No pairs configured.")
	v.empty.Alignment = fyne.TextAlignCenter
	canRun := func(id string) bool { return v.rcloneOK && !v.items[id].Running }
	v.actions = []widgets.ActionSpec{
		actionDryRun:   {Icon: theme.SearchIcon(), Tooltip: "Dry-run (D)", OnTapped: p.OnTest, Enabled: canRun},
		actionRun:      {Icon: theme.MediaPlayIcon(), Tooltip: "Run (R)", OnTapped: p.OnExecute, Enabled: canRun},
		actionLogs:     {Icon: theme.ListIcon(), Tooltip: "Logs (L)", OnTapped: p.OnLogs},
		actionSchedule: {Icon: theme.HistoryIcon(), Tooltip: "Schedule (S)", OnTapped: p.OnSchedule},
		actionEdit:     {Icon: theme.DocumentCreateIcon(), Tooltip: "Edit (E)", OnTapped: p.OnEdit},
		actionDelete:   {Icon: theme.DeleteIcon(), Tooltip: "Delete (Delete)", OnTapped: p.OnDelete, Enabled: func(id string) bool { return !v.items[id].Running }},
	}
	widths, sortColumn, sortDesc := p.ViewState()
	columns := slices.Clone(pairColumns)
	for i, w := range widths {
		if i >= 0 && i < len(columns) && w > 0 {
			columns[i].Width = w
		}
	}
	v.table = newStatusTable(widgets.DataTableConfig{Columns: columns, Actions: v.actions, SortColumn: sortColumn, SortDesc: sortDesc})
	v.table.SetOnRowActivated(p.OnEdit)
	v.table.SetOnSort(p.OnSort)
	v.table.SetOnColumnResized(func(column int, width float32) {
		// the trailing action column has a fixed width
		if column < len(pairColumns) {
			p.OnColumnResized(column, width)
		}
	})
	add := widgets.NewButton(theme.ContentAddIcon(), "Add pair (Ctrl+N)")
	add.Text, add.OnTapped = "Add", p.OnAdd
	settings := widgets.NewButton(theme.SettingsIcon(), "Help & settings (F1)")
	settings.Text, settings.OnTapped = "Settings", p.OnSettings
	quit := widgets.NewButton(theme.LogoutIcon(), "Stop clonecmdr and its schedules. Closing the window keeps it running in the tray.")
	quit.Text, quit.OnTapped = "Shut down", p.OnQuit
	header := container.NewHBox(
		v.rclone,
		layout.NewSpacer(),
		add,
		settings,
		quit,
	)
	v.tabs = widgets.NewTabContainer()
	v.tabs.Hide()
	v.tabs.SetOnEmpty(func() {
		v.tabs.Hide()
		v.split.Refresh()
	})
	v.split = container.NewVSplit(container.NewStack(v.table, container.NewCenter(v.empty)), v.tabs)
	v.split.Offset = 0.6
	v.status = widgets.NewStatusBar()
	v.content = container.NewBorder(header, v.status, nil, nil, v.split)
	return v
}

func (v *MainView) ShowPairs(items []presenter.PairItem) {
	fyne.Do(func() {
		clear(v.items)
		rows := make([]widgets.DataRow, len(items))
		statuses := make([]model.RunStatus, len(items))
		for i, item := range items {
			v.items[item.ID] = item
			rows[i] = widgets.DataRow{Key: item.ID, Cells: pairCells(item)}
			statuses[i] = item.LastStatus
		}
		v.empty.Hidden = len(items) > 0
		v.empty.Refresh()
		v.table.SetStatusRows(rows, statuses)
	})
}

func (v *MainView) SetRcloneStatus(ok bool, text string) {
	fyne.Do(func() {
		v.rcloneOK = ok
		v.rclone.SetText(text)
		if ok {
			v.rclone.Importance = widget.MediumImportance
		} else {
			v.rclone.Importance = widget.DangerImportance
		}
		v.rclone.Refresh()
		v.table.Refresh()
	})
}

func (v *MainView) SetStatus(msg string) {
	fyne.Do(func() { v.status.SetStatus(msg) })
}

func (v *MainView) SetStatusOK(msg string) {
	fyne.Do(func() { v.status.SetStatusOK(msg) })
}

func (v *MainView) SetStatusErr(msg string) {
	fyne.Do(func() { v.status.SetStatusErr(msg) })
}

func (v *MainView) ShowError(msg string) {
	fyne.Do(func() {
		v.win.Show()
		v.showError(msg)
	})
}

func (v *MainView) ShowInfo(title, msg string) {
	fyne.Do(func() {
		v.win.Show()
		v.showInfo(title, msg)
	})
}

func (v *MainView) Confirm(title, msg, confirmLabel string, onYes func()) {
	fyne.Do(func() {
		v.win.Show()
		v.confirm(title, msg, confirmLabel, onYes)
	})
}

func (v *MainView) ShowUpdate(version, notes string, onUpdate func()) {
	fyne.Do(func() {
		v.win.Show()
		v.showUpdate(version, notes, onUpdate)
	})
}

// AddTab appends a tab and shows the tab pane.
func (v *MainView) AddTab(id, title string, content fyne.CanvasObject) {
	v.tabs.Append(id, title, content)
	v.tabs.Show()
	v.split.Refresh()
}

// runAction runs action i for the selected pair if it is enabled for it.
func (v *MainView) runAction(i int) {
	key, ok := v.table.SelectedKey()
	if !ok {
		return
	}
	if a := v.actions[i]; a.Enabled == nil || a.Enabled(key) {
		a.OnTapped(key)
	}
}

func pairCells(item presenter.PairItem) []string {
	return []string{item.Name, item.Mode, item.Source, item.Target, orDash(item.Schedule), orDash(item.NextRun), orDash(item.LastRun), orDash(item.LastType), orDash(item.LastTrigger)}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
