package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// TabContainer shows arbitrary content in closable document tabs identified by id.
type TabContainer struct {
	widget.BaseWidget
	tabs    *container.DocTabs
	items   map[string]*container.TabItem
	onEmpty func()
}

func NewTabContainer() *TabContainer {
	t := &TabContainer{tabs: container.NewDocTabs(), items: map[string]*container.TabItem{}}
	t.tabs.OnClosed = t.closed
	t.ExtendBaseWidget(t)
	return t
}

func (t *TabContainer) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.tabs)
}

// Append adds a tab with the given id, title and content and selects it.
func (t *TabContainer) Append(id, title string, content fyne.CanvasObject) {
	item := container.NewTabItem(title, content)
	t.items[id] = item
	t.tabs.Append(item)
	t.tabs.Select(item)
}

// Select selects the tab with the given id and reports whether it exists.
func (t *TabContainer) Select(id string) bool {
	item, ok := t.items[id]
	if ok {
		t.tabs.Select(item)
	}
	return ok
}

// SetTitle changes the title of the tab with the given id.
func (t *TabContainer) SetTitle(id, title string) {
	if item, ok := t.items[id]; ok {
		item.Text = title
		t.tabs.Refresh()
	}
}

// SetOnEmpty registers the handler called after the last tab was closed.
func (t *TabContainer) SetOnEmpty(handler func()) {
	t.onEmpty = handler
}

// CloseSelected closes the selected tab as if the user had closed it.
func (t *TabContainer) CloseSelected() {
	item := t.tabs.Selected()
	if item == nil {
		return
	}
	t.tabs.Remove(item)
	t.closed(item)
}

func (t *TabContainer) closed(item *container.TabItem) {
	// Focus may still point at the removed content, which would swallow keys and shortcuts.
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Unfocus()
	}
	for id, it := range t.items {
		if it == item {
			delete(t.items, id)
		}
	}
	if len(t.tabs.Items) == 0 && t.onEmpty != nil {
		t.onEmpty()
	}
}
