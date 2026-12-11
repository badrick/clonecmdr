package widgets

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
)

// doubleTapDelay matches Fyne's desktop double-tap interval.
const doubleTapDelay = 300 * time.Millisecond

// resizeSettleDelay is how long a column width must be stable before it is reported.
const resizeSettleDelay = 500 * time.Millisecond

// DataTableColumn describes one table column; Icon columns show the row's icon before the text.
type DataTableColumn struct {
	Title    string
	Width    float32
	Sortable bool
	Icon     bool
}

// DataTableConfig describes the columns and initial sort state; SortColumn -1 means unsorted.
// Non-empty Actions add a trailing action column.
type DataTableConfig struct {
	Columns    []DataTableColumn
	Actions    []ActionSpec
	SortColumn int
	SortDesc   bool
}

// DataRow is one table row; Key identifies it across updates.
type DataRow struct {
	Key         string
	Cells       []string      // one per column, without the action column
	Icon        fyne.Resource // nil = none
	IconTooltip string
}

// DataTable is a read-only string table with a single highlighted row and sortable,
// resizable columns. Sorting itself is left to the onSort handler.
type DataTable struct {
	widget.Table
	config      DataTableConfig
	rows        []DataRow
	selectedRow int
	lastTapRow  int
	lastTapTime time.Time
	sortColumn  int
	sortDesc    bool
	widths      []float32
	resizedCol  int
	resizeTimer *time.Timer

	onRowActivated     func(key string)
	onSelectionChanged func(key string)
	onTypedKey         func(e *fyne.KeyEvent) bool
	onSort             func(column int, desc bool)
	onColumnResized    func(column int, width float32)
}

func NewDataTable(cfg DataTableConfig) *DataTable {
	if len(cfg.Actions) > 0 {
		width := NewActionBar(cfg.Actions...).MinSize().Width + 2*theme.Padding()
		cfg.Columns = append(slices.Clip(cfg.Columns), DataTableColumn{Width: width})
	}
	t := &DataTable{config: cfg, selectedRow: -1, sortColumn: cfg.SortColumn, sortDesc: cfg.SortDesc, widths: make([]float32, len(cfg.Columns))}
	t.Length = t.length
	t.CreateCell = t.createCell
	t.UpdateCell = t.updateCell
	t.OnSelected = t.onSelected
	t.ShowHeaderRow = true
	t.CreateHeader = t.createHeader
	t.UpdateHeader = t.updateHeader
	for i, c := range cfg.Columns {
		t.widths[i] = c.Width
		t.SetColumnWidth(i, c.Width)
	}
	t.ExtendBaseWidget(t)
	return t
}

// SetRows replaces the rows; the highlight follows its key and is cleared when the key is gone.
func (t *DataTable) SetRows(rows []DataRow) {
	selected := -1
	if t.selectedRow >= 0 && t.selectedRow < len(t.rows) {
		key := t.rows[t.selectedRow].Key
		selected = slices.IndexFunc(rows, func(r DataRow) bool { return r.Key == key })
	}
	t.selectedRow = selected
	t.rows = rows
	// Row indices may now refer to other keys, so a pending tap must not complete a double tap.
	t.lastTapTime = time.Time{}
	t.Refresh()
}

// SetIcons replaces the row icons of SetRows, keeping rows, selection and scroll offset.
func (t *DataTable) SetIcons(icons []fyne.Resource) {
	for i := range min(len(t.rows), len(icons)) {
		t.rows[i].Icon = icons[i]
	}
	t.Refresh()
}

// SetOnRowActivated registers the handler called with a row's key when the row is double-tapped
// or Enter is pressed while the table is focused.
func (t *DataTable) SetOnRowActivated(handler func(key string)) {
	t.onRowActivated = handler
}

// SetOnSelectionChanged registers the handler called with the key whenever the highlighted row changes.
func (t *DataTable) SetOnSelectionChanged(handler func(key string)) {
	t.onSelectionChanged = handler
}

// SetOnTypedKey registers the handler for keys the table does not handle itself while focused;
// it returns whether it handled the key.
func (t *DataTable) SetOnTypedKey(handler func(e *fyne.KeyEvent) bool) {
	t.onTypedKey = handler
}

// SetOnSort registers the handler called when a sortable header is tapped.
func (t *DataTable) SetOnSort(handler func(column int, desc bool)) {
	t.onSort = handler
}

// SetOnColumnResized registers the handler called once a column resize has settled.
func (t *DataTable) SetOnColumnResized(handler func(column int, width float32)) {
	t.onColumnResized = handler
}

// SelectedKey returns the key of the highlighted row, or false when no row is highlighted.
func (t *DataTable) SelectedKey() (string, bool) {
	if t.selectedRow < 0 || t.selectedRow >= len(t.rows) {
		return "", false
	}
	return t.rows[t.selectedRow].Key, true
}

// ClearSelection removes the highlight without calling the selection handler.
func (t *DataTable) ClearSelection() {
	t.selectedRow = -1
	t.Refresh()
}

// MoveSelection moves the highlighted row by delta, clamped to the table.
func (t *DataTable) MoveSelection(delta int) {
	n := len(t.rows)
	if n == 0 {
		return
	}
	next := min(max(t.selectedRow+delta, 0), n-1)
	if next == t.selectedRow {
		return
	}
	t.selectedRow = next
	t.scrollToRow(next)
	t.Refresh()
	t.selectionChanged()
}

// TypedKey handles Up, Down and Enter while the table is focused, since window keys are not reached then.
func (t *DataTable) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyUp:
		t.MoveSelection(-1)
	case fyne.KeyDown:
		t.MoveSelection(1)
	case fyne.KeyReturn, fyne.KeyEnter:
		if key, ok := t.SelectedKey(); ok && t.onRowActivated != nil {
			t.onRowActivated(key)
		}
	case fyne.KeySpace:
		// Table would select its internal focus cell, which can differ from the highlighted row.
	default:
		if t.onTypedKey != nil && t.onTypedKey(e) {
			return
		}
		t.Table.TypedKey(e)
	}
}

func (t *DataTable) length() (int, int) {
	return len(t.rows), len(t.config.Columns)
}

func (t *DataTable) createCell() fyne.CanvasObject {
	background := canvas.NewRectangle(color.Transparent)
	// Fyne spaces cells by the padding, so the highlight bleeds into the gap to stay continuous.
	bleed := -theme.Padding() / 2
	backgroundBox := container.New(layout.NewCustomPaddedLayout(bleed, bleed, bleed, bleed), background)
	lbl := widget.NewLabel("")
	lbl.Truncation = fyne.TextTruncateEllipsis
	icon := ttwidget.NewIcon(nil)
	// Inset the icon like the label insets its text.
	iconBox := container.New(layout.NewCustomPaddedLayout(0, 0, theme.InnerPadding(), 0), icon)
	iconBox.Hide()
	// Objects order is [lbl, iconBox]; a hidden iconBox takes no space.
	content := container.NewBorder(nil, nil, iconBox, nil, lbl)
	if len(t.config.Actions) == 0 {
		return container.NewStack(backgroundBox, content)
	}
	// Fyne uses one cell template for all columns, so the action bar is toggled per column.
	bar := NewActionBar(t.config.Actions...)
	bar.Hide()
	return container.NewStack(backgroundBox, content, bar)
}

func (t *DataTable) updateCell(id widget.TableCellID, cell fyne.CanvasObject) {
	stack := cell.(*fyne.Container)
	background := stack.Objects[0].(*fyne.Container).Objects[0].(*canvas.Rectangle)
	content := stack.Objects[1].(*fyne.Container)
	lbl := content.Objects[0].(*widget.Label)
	iconBox := content.Objects[1].(*fyne.Container)
	icon := iconBox.Objects[0].(*ttwidget.Icon)
	if id.Row == t.selectedRow {
		setRectFillColor(background, theme.Color(theme.ColorNameSelection))
	} else {
		setRectFillColor(background, color.Transparent)
	}
	if id.Row < 0 || id.Row >= len(t.rows) {
		iconBox.Hide()
		setLabelText(lbl, "")
		return
	}
	row := t.rows[id.Row]
	if len(t.config.Actions) > 0 {
		bar := stack.Objects[2].(*ActionBar)
		if id.Col == len(t.config.Columns)-1 {
			content.Hide()
			bar.Show()
			// Cells are recycled across rows, so the bar is rebound to this row's key.
			bar.Bind(row.Key)
			return
		}
		bar.Hide()
		content.Show()
	}
	if t.config.Columns[id.Col].Icon && row.Icon != nil {
		if icon.Resource != row.Icon {
			icon.SetResource(row.Icon)
		}
		if icon.ToolTip() != row.IconTooltip {
			icon.SetToolTip(row.IconTooltip)
		}
		iconBox.Show()
	} else {
		iconBox.Hide()
	}
	text := ""
	if id.Col < len(row.Cells) {
		text = row.Cells[id.Col]
	}
	setLabelText(lbl, text)
}

func (t *DataTable) createHeader() fyne.CanvasObject {
	button := widget.NewButton("", nil)
	button.Alignment = widget.ButtonAlignLeading
	button.Importance = widget.LowImportance
	return button
}

func (t *DataTable) updateHeader(id widget.TableCellID, cell fyne.CanvasObject) {
	button := cell.(*widget.Button)
	// Fyne has no resize event, but sizes header cells to the column width before UpdateHeader.
	if width := button.Size().Width; width > 0 && width != t.widths[id.Col] {
		t.widths[id.Col] = width
		t.scheduleResizeReport(id.Col)
	}
	column := t.config.Columns[id.Col]
	button.OnTapped = nil
	text := column.Title
	if column.Sortable {
		button.OnTapped = func() { t.sortByColumn(id.Col) }
		if t.sortColumn == id.Col {
			if t.sortDesc {
				text += " ↓"
			} else {
				text += " ↑"
			}
		}
	}
	if button.Text != text {
		button.SetText(text)
	}
}

// onSelected moves the custom row highlight; Fyne's cell selection stays cleared,
// so every tap reselects, which is used to detect double taps.
func (t *DataTable) onSelected(id widget.TableCellID) {
	t.UnselectAll()
	if id.Row < 0 || id.Row >= len(t.rows) {
		return
	}
	now := time.Now()
	doubleTapped := id.Row == t.lastTapRow && now.Sub(t.lastTapTime) < doubleTapDelay
	t.lastTapRow, t.lastTapTime = id.Row, now
	if t.selectedRow != id.Row {
		t.selectedRow = id.Row
		t.Refresh()
		t.selectionChanged()
	}
	if doubleTapped && t.onRowActivated != nil {
		t.lastTapTime = time.Time{}
		t.onRowActivated(t.rows[id.Row].Key)
	}
}

func (t *DataTable) selectionChanged() {
	if key, ok := t.SelectedKey(); ok && t.onSelectionChanged != nil {
		t.onSelectionChanged(key)
	}
}

// scrollToRow makes row visible. Fyne's ScrollTo hides rows above the viewport
// under the header row, so scrolling to the previous row first reveals it.
func (t *DataTable) scrollToRow(row int) {
	if row == 0 {
		// ScrollToTop resets the offset but does not refresh the scroller; ScrollTo then applies it.
		t.ScrollToTop()
		t.ScrollTo(widget.TableCellID{Row: 0, Col: 0})
		return
	}
	t.ScrollTo(widget.TableCellID{Row: row - 1, Col: 0})
	t.ScrollTo(widget.TableCellID{Row: row, Col: 0})
}

// sortByColumn toggles the direction for the active column or starts ascending on a new one.
func (t *DataTable) sortByColumn(column int) {
	if t.sortColumn != column {
		t.sortColumn = column
		t.sortDesc = false
	} else {
		t.sortDesc = !t.sortDesc
	}
	t.Refresh()
	if t.onSort != nil {
		t.onSort(t.sortColumn, t.sortDesc)
	}
}

// scheduleResizeReport reports column once the drag has paused, since no drag-end event reaches us.
func (t *DataTable) scheduleResizeReport(column int) {
	t.resizedCol = column
	if t.resizeTimer == nil {
		t.resizeTimer = time.AfterFunc(resizeSettleDelay, func() { fyne.Do(t.reportResize) })
	} else {
		t.resizeTimer.Reset(resizeSettleDelay)
	}
}

func (t *DataTable) reportResize() {
	if t.onColumnResized != nil {
		t.onColumnResized(t.resizedCol, t.widths[t.resizedCol])
	}
}

// setRectFillColor skips unchanged colors so unaffected rows are not repainted.
func setRectFillColor(r *canvas.Rectangle, c color.Color) {
	if r.FillColor != c {
		r.FillColor = c
	}
}

// setLabelText skips unchanged text, since SetText always refreshes.
func setLabelText(lbl *widget.Label, text string) {
	if lbl.Text != text {
		lbl.SetText(text)
	}
}
