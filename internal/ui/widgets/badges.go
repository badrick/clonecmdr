package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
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

func (b *Badges) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.box)
}

func (b *Badges) rebuild() {
	rowHeight := widget.NewLabel(b.empty).MinSize().Height
	if len(b.items) == 0 {
		hint := widget.NewLabel(b.empty)
		hint.Importance = widget.LowImportance
		b.box.Objects = []fyne.CanvasObject{hint}
	} else {
		objs := make([]fyne.CanvasObject, len(b.items))
		for i, item := range b.items {
			objs[i] = newChip(item, rowHeight, func() {
				if b.OnRemoved != nil {
					b.OnRemoved(i)
				}
			})
		}
		b.box.Objects = objs
	}
	b.box.Refresh()
	b.Refresh()
	if b.OnChanged != nil {
		b.OnChanged()
	}
}

// chip is a compact pill with caption-size text and a remove icon.
type chip struct {
	ttwidget.ToolTipWidget
	item      Badge
	rowHeight float32 // the pill is centered in a row of at least this height
	onRemove  func()
}

func newChip(item Badge, rowHeight float32, onRemove func()) *chip {
	c := &chip{item: item, rowHeight: rowHeight, onRemove: onRemove}
	c.ExtendBaseWidget(c)
	c.SetToolTip(item.Tooltip)
	return c
}

func (c *chip) CreateRenderer() fyne.WidgetRenderer {
	r := &chipRenderer{
		chip:   c,
		bg:     canvas.NewRectangle(color.Transparent),
		text:   canvas.NewText(c.item.Text, color.Transparent),
		remove: newTapIcon(theme.CancelIcon(), c.onRemove),
	}
	r.text.TextStyle = fyne.TextStyle{Monospace: true}
	r.Refresh()
	return r
}

type chipRenderer struct {
	chip   *chip
	bg     *canvas.Rectangle
	text   *canvas.Text
	remove *tapIcon
}

func (r *chipRenderer) padding() (h, v, gap float32) {
	p := theme.Padding()
	return 2 * p, p, p
}

func (r *chipRenderer) iconSize() float32 {
	return r.text.TextSize
}

func (r *chipRenderer) MinSize() fyne.Size {
	h, v, gap := r.padding()
	t := r.text.MinSize()
	return fyne.NewSize(h+t.Width+gap+r.iconSize()+h*3/4, fyne.Max(t.Height+2*v, r.chip.rowHeight))
}

func (r *chipRenderer) Layout(size fyne.Size) {
	h, v, gap := r.padding()
	t := r.text.MinSize()
	pill := t.Height + 2*v
	r.bg.Move(fyne.NewPos(0, (size.Height-pill)/2))
	r.bg.Resize(fyne.NewSize(size.Width, pill))
	r.bg.CornerRadius = pill / 2
	r.text.Move(fyne.NewPos(h, (size.Height-t.Height)/2))
	r.text.Resize(t)
	icon := r.iconSize()
	r.remove.Move(fyne.NewPos(h+t.Width+gap, (size.Height-icon)/2))
	r.remove.Resize(fyne.NewSquareSize(icon))
}

func (r *chipRenderer) Refresh() {
	fill := theme.Color(theme.ColorNamePrimary)
	if r.chip.item.Warning {
		fill = theme.Color(theme.ColorNameWarning)
	}
	cr, cg, cb, _ := fill.RGBA()
	r.bg.FillColor = color.NRGBA{R: uint8(cr >> 8), G: uint8(cg >> 8), B: uint8(cb >> 8), A: 0x40}
	r.text.Color = theme.Color(theme.ColorNameForeground)
	r.text.TextSize = theme.CaptionTextSize()
	r.bg.Refresh()
	r.text.Refresh()
	r.remove.Refresh()
}

func (r *chipRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.text, r.remove}
}

func (r *chipRenderer) Destroy() {}

// tapIcon is an icon without button chrome that calls onTapped.
type tapIcon struct {
	widget.BaseWidget
	icon     fyne.Resource
	onTapped func()
}

func newTapIcon(icon fyne.Resource, onTapped func()) *tapIcon {
	t := &tapIcon{icon: icon, onTapped: onTapped}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tapIcon) Tapped(*fyne.PointEvent) {
	if t.onTapped != nil {
		t.onTapped()
	}
}

func (t *tapIcon) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (t *tapIcon) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewIcon(t.icon))
}
