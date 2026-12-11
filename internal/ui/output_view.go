package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// OutputView implements presenter.OutputView; closing the tab does not stop the run.
type OutputView struct {
	grid    *widget.TextGrid
	status  *widget.Label
	content fyne.CanvasObject
}

func newOutputView() *OutputView {
	v := &OutputView{grid: widget.NewTextGrid(), status: widget.NewLabel("Running...")}
	// NewTextGrid defaults to ScrollNone, where ScrollToBottom panics
	v.grid.Scroll = fyne.ScrollBoth
	v.content = container.NewBorder(nil, container.NewHBox(v.status), nil, nil, v.grid)
	return v
}

func (v *OutputView) Append(lines string) {
	fyne.Do(func() {
		v.grid.Append(lines)
		v.grid.ScrollToBottom()
	})
}

func (v *OutputView) Done(summary string) {
	fyne.Do(func() { v.status.SetText(summary) })
}
