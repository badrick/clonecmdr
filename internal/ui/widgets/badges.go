package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
)

type Badge struct {
	Text    string
	Tooltip string // optional
	Warning bool
}

// Badges is a wrapping list of removable chips.
type Badges struct {
	widget.BaseWidget
	OnRemoved func(index int)
	// OnChanged lets the parent relayout; the wrap height is only known after layout.
	OnChanged func()

	items []Badge
	empty string
	box   *fyne.Container
}

// NewBadges creates an empty list; empty is shown while there are no items.
func NewBadges(empty string) *Badges {
	b := &Badges{empty: empty, box: container.New(layout.NewRowWrapLayout())}
	b.ExtendBaseWidget(b)
	b.rebuild()
	return b
}

func (b *Badges) SetItems(items []Badge) {
	b.items = items
	b.rebuild()
}

func (b *Badges) Items() []Badge {
	return b.items
}

func (b *Badges) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.box)
}

func (b *Badges) rebuild() {
	if len(b.items) == 0 {
		hint := widget.NewLabel(b.empty)
		hint.Importance = widget.LowImportance
		b.box.Objects = []fyne.CanvasObject{hint}
	} else {
		objs := make([]fyne.CanvasObject, len(b.items))
		for i, item := range b.items {
			objs[i] = b.chip(i, item)
		}
		b.box.Objects = objs
	}
	b.box.Refresh()
	b.Refresh()
	if b.OnChanged != nil {
		b.OnChanged()
	}
}

func (b *Badges) chip(index int, item Badge) fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	if item.Warning {
		r, g, bl, _ := theme.Color(theme.ColorNameWarning).RGBA()
		bg.FillColor = color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: 0x50}
	}
	bg.CornerRadius = theme.InputRadiusSize()

	label := ttwidget.NewLabelWithStyle(item.Text, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	if item.Tooltip != "" {
		label.SetToolTip(item.Tooltip)
	}
	remove := NewButton(theme.CancelIcon(), "Remove")
	remove.Importance = widget.LowImportance
	remove.OnTapped = func() {
		if b.OnRemoved != nil {
			b.OnRemoved(index)
		}
	}
	return container.NewStack(bg, container.NewHBox(label, remove))
}
