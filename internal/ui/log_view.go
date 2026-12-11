package ui

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"clonecmdr/internal/model"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui/widgets"
)

var logColumns = []widgets.DataTableColumn{
	{Title: "Started", Width: 180, Icon: true},
	{Title: "Completed", Width: 160},
	{Title: "Trigger", Width: 90},
	{Title: "Type", Width: 70},
}

// LogView implements presenter.LogView: run table on the left, selected log on the right.
type LogView struct {
	table   *StatusTable
	text    *widget.TextGrid
	content fyne.CanvasObject
}

func newLogView(p *presenter.LogPresenter) *LogView {
	v := &LogView{text: widget.NewTextGrid()}
	v.text.Scroll = fyne.ScrollBoth
	v.table = newStatusTable(widgets.DataTableConfig{Columns: logColumns, SortColumn: -1})
	// row keys are the entry indexes
	v.table.SetOnSelectionChanged(func(key string) {
		if i, err := strconv.Atoi(key); err == nil {
			p.OnSelect(i)
		}
	})
	split := container.NewHSplit(v.table, v.text)
	split.Offset = 0.4
	toolbar := container.NewHBox(widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), p.OnRefresh))
	v.content = container.NewBorder(toolbar, nil, nil, nil, split)
	return v
}

func (v *LogView) ShowEntries(items []presenter.LogItem) {
	fyne.Do(func() {
		rows := make([]widgets.DataRow, len(items))
		statuses := make([]model.RunStatus, len(items))
		for i, item := range items {
			rows[i] = widgets.DataRow{Key: strconv.Itoa(i), Cells: []string{item.Started, orDash(item.Completed), item.Trigger, item.Type}}
			statuses[i] = item.Status
		}
		v.table.ClearSelection()
		v.table.SetStatusRows(rows, statuses)
		// from no selection this selects the first row, which loads its log
		v.table.MoveSelection(1)
	})
}

func (v *LogView) ShowContent(text string) {
	fyne.Do(func() {
		v.text.SetText(text)
		v.text.ScrollToTop()
	})
}
