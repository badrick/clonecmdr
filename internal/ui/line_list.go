package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// lineList is a read-only, virtualized list of monospace text lines; UI thread only.
// It replaces TextGrid, whose per-character canvas objects leaked native memory on every run.
type lineList struct {
	widget.List
	lines []string
}

func newLineList() *lineList {
	l := &lineList{}
	l.Length = func() int { return len(l.lines) }
	l.CreateItem = func() fyne.CanvasObject {
		lbl := widget.NewLabel("")
		lbl.TextStyle.Monospace = true
		lbl.Truncation = fyne.TextTruncateEllipsis
		return lbl
	}
	l.UpdateItem = func(id widget.ListItemID, o fyne.CanvasObject) {
		o.(*widget.Label).SetText(l.lines[id])
	}
	l.ExtendBaseWidget(l)
	return l
}

// SetText replaces all lines.
func (l *lineList) SetText(text string) {
	l.lines = splitLines(text)
	l.Refresh()
}

// Append adds lines.
func (l *lineList) Append(text string) {
	l.lines = append(l.lines, splitLines(text)...)
	l.Refresh()
}

func (l *lineList) Clear() {
	l.lines = nil
	l.Refresh()
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
