package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	fynetooltip "github.com/dweymouth/fyne-tooltip"
)

// Modal is a centered modal pop-up with a bold title, a separator, the content and a footer row.
type Modal struct {
	popUp    *widget.PopUp
	onClosed func()
}

func NewModal(canvas fyne.Canvas, title string, content, footer fyne.CanvasObject) *Modal {
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	body := container.NewBorder(container.NewVBox(heading, widget.NewSeparator()), footer, nil, nil, content)
	p := 2 * theme.Padding()
	padded := container.New(layout.NewCustomPaddedLayout(p, p, p, p), body)
	popUp := widget.NewModalPopUp(padded, canvas)
	fynetooltip.AddPopUpToolTipLayer(popUp)
	return &Modal{popUp: popUp}
}

// Show shows the modal at size, grown to its minimum size where smaller.
func (m *Modal) Show(size fyne.Size) {
	m.popUp.Resize(size.Max(m.popUp.MinSize()))
	m.popUp.Show()
}

// Hide closes the modal and calls the close handler once.
func (m *Modal) Hide() {
	if !m.popUp.Visible() {
		return
	}
	m.popUp.Hide()
	fynetooltip.DestroyPopUpToolTipLayer(m.popUp)
	if m.onClosed != nil {
		m.onClosed()
	}
}

func (m *Modal) SetOnClosed(f func()) {
	m.onClosed = f
}
