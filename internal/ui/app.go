package ui

import (
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver"
	fynetooltip "github.com/dweymouth/fyne-tooltip"

	"clonecmdr/internal/assets"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/quotes"
	apptheme "clonecmdr/internal/ui/theme"
	"clonecmdr/internal/ui/widgets"
)

const appID = "clonecmdr"

// App owns the fyne app and main window and implements presenter.Navigator.
// Closing the window quits the UI process; the service keeps running in the tray.
type App struct {
	fyne         fyne.App
	win          fyne.Window
	presenter    *presenter.MainPresenter
	mainView     *MainView
	version      string
	shortcutList []shortcut
	// UI thread only:
	outputs  map[string]*OutputView // by pair id; may hold the view of a closed tab until the pair runs again
	onEscape func()                 // cancels the open dialog; nil when none is open
	onEnter  func()                 // confirms the open dialog; nil when it has no Enter action
	restart  bool
}

func NewApp(mainPresenter *presenter.MainPresenter, version, themeMode string, scale int) *App {
	setScale(scale)
	a := &App{fyne: app.NewWithID(appID), presenter: mainPresenter, version: version, outputs: map[string]*OutputView{}}
	a.fyne.Settings().SetTheme(apptheme.New(apptheme.Parse(themeMode)))
	a.fyne.SetIcon(assets.Icon)
	a.win = a.fyne.NewWindow("clonecmdr - " + quotes.RandomTitleQuote())
	a.win.Resize(fyne.NewSize(1100, 600))
	a.fyne.Lifecycle().SetOnStarted(a.maximize)
	if runtime.GOOS == "linux" {
		// GNOME hides the tray icon, so tell the user the service is still there
		a.win.SetCloseIntercept(func() {
			a.fyne.SendNotification(fyne.NewNotification("clonecmdr", "Still running in the background. Open clonecmdr again to show the window."))
			a.win.Close()
		})
	}

	a.mainView = newMainView(a.win, mainPresenter)
	a.mainView.showError, a.mainView.confirm = a.showError, a.confirm
	a.mainView.showInfo, a.mainView.showUpdate = a.showInfo, a.showUpdate
	mainPresenter.Attach(a.mainView, a)
	a.win.SetContent(fynetooltip.AddWindowToolTipLayer(a.mainView.content, a.win.Canvas()))
	a.shortcutList = a.shortcuts()
	a.registerShortcuts()
	return a
}

func (a *App) Run() {
	a.win.ShowAndRun()
}

// Show brings the main window to the front; safe to call from any goroutine.
func (a *App) Show() {
	fyne.Do(func() {
		a.win.Show()
		a.win.RequestFocus()
		a.runNative(foregroundHWND)
	})
}

func (a *App) Quit() {
	fyne.Do(a.fyne.Quit)
}

func (a *App) Restart() {
	fyne.Do(func() {
		a.restart = true
		a.fyne.Quit()
	})
}

// RestartRequested reports whether Run returned because of Restart.
func (a *App) RestartRequested() bool {
	return a.restart
}

func (a *App) OpenPairForm(p *presenter.PairPresenter) {
	v := newPairView(a.win, p)
	v.showDialog = a.showDialog
	v.dlg = a.showDialog(p.Title(), v.content, v.footer, fyne.NewSize(800, 560), v.cancel, nil)
	p.Attach(v)
}

func (a *App) OpenSchedule(p *presenter.SchedulePresenter) {
	v := newScheduleView(p)
	v.dlg = a.showDialog(p.Title(), v.content, v.footer, fyne.NewSize(500, 400), v.cancel, nil)
	p.Attach(v)
}

func (a *App) OpenOutput(pairID, title string, p *presenter.OutputPresenter) {
	id := "output:" + pairID
	if v, ok := a.outputs[pairID]; ok && a.mainView.tabs.Select(id) {
		v.Clear()
		a.mainView.tabs.SetTitle(id, title)
		p.Attach(v)
		return
	}
	v := newOutputView()
	a.outputs[pairID] = v
	p.Attach(v)
	a.mainView.AddTab(id, title, v.content)
}

func (a *App) OpenLogs(p *presenter.LogPresenter) {
	id := "logs:" + p.PairID()
	if a.mainView.tabs.Select(id) {
		return
	}
	v := newLogView(p)
	p.Attach(v)
	a.mainView.AddTab(id, p.Title(), v.content)
}

func (a *App) OpenSettings(p *presenter.SettingsPresenter) {
	v := newSettingsView(p, a.version, a.shortcutList)
	v.dlg = a.showDialog("Help & settings", v.content, v.footer, fyne.Size{}, v.cancel, nil)
	p.Attach(v)
}

// showDialog shows a modal on the main window; Esc and Enter (while no widget has focus) run onEscape and onEnter.
func (a *App) showDialog(title string, content, footer fyne.CanvasObject, size fyne.Size, onEscape, onEnter func()) *widgets.Modal {
	m := widgets.NewModal(a.win.Canvas(), title, content, footer)
	prevEscape, prevEnter := a.onEscape, a.onEnter
	a.onEscape, a.onEnter = onEscape, onEnter
	m.SetOnClosed(func() { a.onEscape, a.onEnter = prevEscape, prevEnter })
	m.Show(size)
	return m
}

func (a *App) maximize() {
	a.runNative(maximizeHWND)
}

func (a *App) runNative(f func(hwnd uintptr)) {
	nw, ok := a.win.(driver.NativeWindow)
	if !ok {
		return
	}
	nw.RunNative(func(ctx any) {
		if c, ok := ctx.(driver.WindowsWindowContext); ok {
			f(c.HWND)
		}
	})
}
