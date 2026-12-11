package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ActionSpec configures one action button in an ActionBar.
type ActionSpec struct {
	Icon     fyne.Resource
	Tooltip  string
	OnTapped func(key string)
	Enabled  func(key string) bool // nil = always enabled
}

// ActionBar displays action buttons bound to a data key.
type ActionBar struct {
	widget.BaseWidget
	row     *fyne.Container
	specs   []ActionSpec
	buttons []*Button
	key     string
}

// NewActionBar creates the action buttons; their OnTapped handlers receive the key set by Bind.
func NewActionBar(specs ...ActionSpec) *ActionBar {
	a := &ActionBar{specs: specs}
	slots := make([]fyne.CanvasObject, 0, len(specs))
	for _, s := range specs {
		b := NewButton(s.Icon, s.Tooltip)
		if s.OnTapped != nil {
			b.OnTapped = func() { s.OnTapped(a.key) }
		}
		b.Importance = widget.LowImportance
		a.buttons = append(a.buttons, b)
		slots = append(slots, b)
	}
	// Negative padding overlaps the low-importance buttons, which have no visible background.
	a.row = container.New(layout.NewCustomPaddedHBoxLayout(-8), slots...)
	a.ExtendBaseWidget(a)
	return a
}

func (a *ActionBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(a.row)
}

// Bind binds the bar to key: OnTapped handlers receive it and buttons are enabled for it.
func (a *ActionBar) Bind(key string) {
	a.key = key
	for i, s := range a.specs {
		b := a.buttons[i]
		enabled := s.Enabled == nil || s.Enabled(key)
		// Guards avoid repainting, since Bind runs for every cell update.
		if enabled == b.Disabled() {
			if enabled {
				b.Enable()
			} else {
				b.Disable()
			}
		}
	}
}
