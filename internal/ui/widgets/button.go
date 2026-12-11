package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
)

// Button is an icon button that shows a tooltip on hover.
type Button struct {
	*ttwidget.Button
}

// NewButton creates a button; an empty tooltip shows none.
func NewButton(icon fyne.Resource, tooltip string) *Button {
	// Built without ttwidget.NewButtonWithIcon, which would bind refreshes to the inner button.
	button := &Button{Button: &ttwidget.Button{Button: widget.Button{Icon: icon}}}
	if tooltip != "" {
		button.SetToolTip(tooltip)
	}
	button.ExtendBaseWidget(button)
	return button
}

// MouseIn, MouseMoved and MouseOut only drive the tooltip, skipping the hover highlight.
func (b *Button) MouseIn(e *desktop.MouseEvent) {
	b.ToolTipWidgetExtend.MouseIn(e)
}

func (b *Button) MouseMoved(e *desktop.MouseEvent) {
	b.ToolTipWidgetExtend.MouseMoved(e)
}

func (b *Button) MouseOut() {
	b.ToolTipWidgetExtend.MouseOut()
}
