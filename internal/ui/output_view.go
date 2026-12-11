package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// OutputView implements presenter.OutputView; closing the tab does not stop the run.
type OutputView struct {
	list    *lineList
	status  *widget.Label
	content fyne.CanvasObject
}

func newOutputView() *OutputView {
	v := &OutputView{list: newLineList(), status: widget.NewLabel("Running...")}
	v.content = container.NewBorder(nil, container.NewHBox(v.status), nil, nil, v.list)
	return v
}

func (v *OutputView) Append(lines string) {
	fyne.Do(func() {
		v.list.Append(lines)
		v.list.ScrollToBottom()
	})
}

// Clear resets the view for a new run; call on the UI thread.
func (v *OutputView) Clear() {
	v.list.Clear()
	v.status.SetText("Running...")
}

func (v *OutputView) Done(summary string) {
	fyne.Do(func() { v.status.SetText(summary) })
}
