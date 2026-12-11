package presenter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"clonecmdr/internal/model"
)

const rcloneInstallHint = "Install rclone from https://rclone.org/install/ and make sure it is in PATH."

// Services are the model services shared by the presenters.
type Services struct {
	Rclone    model.Rclone
	Pairs     *model.PairStore
	Settings  *model.SettingsStore
	UIState   *model.UIStateStore
	Logs      *model.LogStore
	Runs      *model.RunService
	Scheduler *model.Scheduler
	ConfigDir string
	Version   string
}

type MainPresenter struct {
	rclone    model.Rclone
	pairs     *model.PairStore
	settings  *model.SettingsStore
	uiState   *model.UIStateStore
	logs      *model.LogStore
	runs      *model.RunService
	scheduler *model.Scheduler
	configDir string
	version   string

	sortColumn pairColumn // -1 = unsorted
	sortDesc   bool

	view MainView
	nav  Navigator
}

func NewMainPresenter(s Services) *MainPresenter {
	return &MainPresenter{
		rclone:     s.Rclone,
		pairs:      s.Pairs,
		settings:   s.Settings,
		uiState:    s.UIState,
		logs:       s.Logs,
		runs:       s.Runs,
		scheduler:  s.Scheduler,
		configDir:  s.ConfigDir,
		version:    s.Version,
		sortColumn: -1,
	}
}

func (p *MainPresenter) Attach(view MainView, nav Navigator) {
	p.view = errorLoggingView{view}
	p.nav = nav
}

func (p *MainPresenter) Start() {
	// load errors are already reported by the explicit Refresh; don't repeat them on every run event
	p.runs.OnChange(func(e model.RunEvent) {
		p.refresh(false)
		p.runStatus(e)
	})
	if err := p.scheduler.Start(); err != nil {
		p.view.ShowError(fmt.Sprintf("Some schedules could not be loaded:\n%v", err))
	}
	p.Refresh()
	if pairs, err := p.pairs.List(); err == nil {
		p.view.SetStatus(fmt.Sprintf("Ready. %d pair(s) loaded.", len(pairs)))
	}
	go p.checkRclone()
	go func() {
		if err := model.RemoveOldExecutable(); err != nil {
			slog.Error("could not remove old executable", "err", err)
		}
	}()
	if st, err := p.settings.Load(); err == nil && !st.DisableUpdateCheck {
		p.CheckForUpdate(false)
	}
}

func (p *MainPresenter) Refresh() {
	p.refresh(true)
}

// ViewState loads the saved column widths and sort state and applies the sort to later refreshes.
func (p *MainPresenter) ViewState() (widths map[int]float32, sortColumn int, sortDesc bool) {
	st, err := p.uiState.Load()
	if err != nil {
		slog.Error("could not load ui state", "err", err)
	}
	// columns after pairColLastTrigger were removed
	if st.PairSortColumn != nil && *st.PairSortColumn <= int(pairColLastTrigger) {
		p.sortColumn, p.sortDesc = pairColumn(*st.PairSortColumn), st.PairSortDesc
	}
	return st.PairColumnWidths, int(p.sortColumn), p.sortDesc
}

func (p *MainPresenter) OnSort(column int, desc bool) {
	p.sortColumn, p.sortDesc = pairColumn(column), desc
	p.refresh(false)
	if err := p.uiState.Update(func(st *model.UIState) {
		st.PairSortColumn, st.PairSortDesc = &column, desc
	}); err != nil {
		slog.Error("could not save sort", "err", err)
	}
}

func (p *MainPresenter) OnColumnResized(column int, width float32) {
	if err := p.uiState.Update(func(st *model.UIState) {
		if st.PairColumnWidths == nil {
			st.PairColumnWidths = map[int]float32{}
		}
		st.PairColumnWidths[column] = width
	}); err != nil {
		slog.Error("could not save column width", "err", err)
	}
}

func (p *MainPresenter) OnAdd() {
	p.nav.OpenPairForm(NewPairPresenter(p.rclone, p.pairs, p.runs, "", p.pairSaved))
}

func (p *MainPresenter) OnEdit(id string) {
	p.nav.OpenPairForm(NewPairPresenter(p.rclone, p.pairs, p.runs, id, p.pairSaved))
}

func (p *MainPresenter) OnSchedule(id string) {
	pair, err := p.pairs.Get(id)
	if err != nil {
		p.view.ShowError(err.Error())
		return
	}
	p.nav.OpenSchedule(NewSchedulePresenter(p.pairs, pair, func(name string) {
		p.pairsChanged()
		p.view.SetStatusOK(fmt.Sprintf("Schedule of %q saved.", name))
	}))
}

func (p *MainPresenter) OnDelete(id string) {
	pair, err := p.pairs.Get(id)
	if err != nil {
		p.view.ShowError(err.Error())
		return
	}
	if p.runs.IsRunning(id) {
		p.view.ShowError(fmt.Sprintf("%q is running and cannot be deleted.", pair.Name))
		return
	}
	p.view.Confirm("Delete pair", fmt.Sprintf("Delete %q and all its logs?", pair.Name), "Delete", func() {
		if p.runs.IsRunning(id) {
			p.view.ShowError(fmt.Sprintf("%q is running and cannot be deleted.", pair.Name))
			return
		}
		if err := p.pairs.Delete(id); err != nil {
			p.view.ShowError(fmt.Sprintf("Could not delete pair: %v", err))
			return
		}
		if err := p.logs.DeleteAll(id); err != nil {
			p.view.ShowError(fmt.Sprintf("Pair deleted, but its logs could not be removed: %v", err))
		} else {
			p.view.SetStatusOK(fmt.Sprintf("Pair %q deleted.", pair.Name))
		}
		p.pairsChanged()
	})
}

func (p *MainPresenter) OnTest(id string) {
	p.startRun(id, model.TriggerDryRun, "Dry-run: ")
}

func (p *MainPresenter) OnExecute(id string) {
	p.startRun(id, model.TriggerManual, "Run: ")
}

func (p *MainPresenter) OnLogs(id string) {
	pair, err := p.pairs.Get(id)
	if err != nil {
		p.view.ShowError(err.Error())
		return
	}
	p.nav.OpenLogs(NewLogPresenter(p.logs, p.runs, pair))
}

func (p *MainPresenter) OnSettings() {
	p.nav.OpenSettings(NewSettingsPresenter(p.settings, p.pairs, p.logs, p.configDir, func() {
		p.view.SetStatusOK("Settings saved.")
	}, func() { p.CheckForUpdate(true) }))
}

func (p *MainPresenter) OnQuit() {
	p.quit(false)
}

// quit exits the app, or restarts it when restart is set, after confirming to cancel active runs.
func (p *MainPresenter) quit(restart bool) {
	exit, label := p.nav.Quit, "Quit"
	if restart {
		exit, label = p.nav.Restart, "Restart"
	}
	n := p.runs.Active()
	if n == 0 {
		p.scheduler.Stop()
		exit()
		return
	}
	p.view.Confirm(label, fmt.Sprintf("%d run(s) still active. Cancel them and %s?", n, strings.ToLower(label)), label, func() {
		p.scheduler.Stop()
		p.runs.CancelAll()
		// a run leaves Active() only after rclone exited and its log is closed
		go func() {
			for i := 0; i < 50 && p.runs.Active() > 0; i++ {
				time.Sleep(100 * time.Millisecond)
			}
			exit()
		}()
	})
}

// startRun opens an output tab titled titlePrefix + pair name and runs the pair in the background.
func (p *MainPresenter) startRun(id string, trigger model.Trigger, titlePrefix string) {
	pair, err := p.pairs.Get(id)
	if err != nil {
		p.view.ShowError(err.Error())
		return
	}
	if p.runs.IsRunning(id) {
		p.view.SetStatusErr(fmt.Sprintf("%q is already running.", pair.Name))
		return
	}
	out := NewOutputPresenter()
	p.nav.OpenOutput(id, titlePrefix+pair.Name, out)
	go func() {
		out.Finish(p.runs.Run(context.Background(), id, trigger, out))
	}()
}

func (p *MainPresenter) pairSaved(name string) {
	p.pairsChanged()
	p.view.SetStatusOK(fmt.Sprintf("Pair %q saved.", name))
}

// pairsChanged re-registers schedules and refreshes the list after any pair or schedule change.
func (p *MainPresenter) pairsChanged() {
	if err := p.scheduler.Reload(); err != nil {
		p.view.ShowError(fmt.Sprintf("Some schedules could not be loaded:\n%v", err))
	}
	p.Refresh()
}

func (p *MainPresenter) refresh(showErr bool) {
	pairs, err := p.pairs.List()
	if err != nil {
		if showErr {
			p.view.ShowError(fmt.Sprintf("Could not load pairs: %v", err))
		}
		return
	}
	items := make([]PairItem, len(pairs))
	for i, pair := range pairs {
		items[i] = p.toItem(pair)
	}
	if p.sortColumn >= 0 {
		slices.SortStableFunc(items, func(a, b PairItem) int { return comparePairs(a, b, p.sortColumn, p.sortDesc) })
	}
	p.view.ShowPairs(items)
}

func (p *MainPresenter) toItem(pair model.Pair) PairItem {
	item := PairItem{
		ID:      pair.ID,
		Name:    pair.Name,
		Mode:    string(pair.Mode),
		Source:  pair.Source.String(),
		Target:  pair.Target.String(),
		Running: p.runs.IsRunning(pair.ID),
	}
	if pair.Schedule.Enabled {
		item.Schedule = pair.Schedule.Cron
		if next, ok := p.scheduler.Next(pair.ID); ok {
			item.NextRun = next.Format(nextRunLayout)
			item.NextRunAt = next
		}
	}
	if e, ok, err := p.logs.Latest(pair.ID); err == nil && ok {
		item.LastRun, item.LastType, item.LastStatus, item.LastRunAt = e.Started.Format(logTimeLayout), string(e.Type), e.Status, e.Started
		item.LastTrigger = string(e.Trigger)
		if e.Status == model.RunStatusRunning && !item.Running {
			item.LastStatus = RunStatusIncomplete
		}
	}
	return item
}

// runStatus reports run starts and ends of all triggers in the status bar.
func (p *MainPresenter) runStatus(e model.RunEvent) {
	pair, err := p.pairs.Get(e.PairID)
	if err != nil {
		return
	}
	kind := "Run"
	switch e.Trigger {
	case model.TriggerDryRun:
		kind = "Dry-run"
	case model.TriggerSchedule:
		kind = "Scheduled run"
	}
	prefix := fmt.Sprintf("%s %q", kind, pair.Name)
	var exitErr *model.ExitError
	switch {
	case e.Running:
		p.view.SetStatus(prefix + " started.")
	case errors.Is(e.Err, model.ErrAlreadyRunning):
		p.view.SetStatusErr(prefix + " skipped: the previous run is still in progress.")
	case errors.Is(e.Err, context.Canceled):
		p.view.SetStatus(prefix + " cancelled.")
	case errors.As(e.Err, &exitErr):
		p.view.SetStatusErr(fmt.Sprintf("%s failed (exit code %d).", prefix, exitErr.Code))
	case e.Err != nil:
		p.view.SetStatusErr(fmt.Sprintf("%s failed: %v", prefix, e.Err))
	default:
		p.view.SetStatusOK(prefix + " finished successfully.")
	}
}

func (p *MainPresenter) checkRclone() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	version, err := p.rclone.Version(ctx)
	if err != nil {
		p.view.SetRcloneStatus(false, "rclone not available")
		p.view.ShowError(fmt.Sprintf("%v\n\n%s", err, rcloneInstallHint))
		return
	}
	slog.Info("rclone found", "version", version)
	p.view.SetRcloneStatus(true, version)
}

// errorLoggingView writes every error shown to the user to the app log.
type errorLoggingView struct {
	MainView
}

func (v errorLoggingView) ShowError(msg string) {
	slog.Error(msg)
	first, _, _ := strings.Cut(msg, "\n")
	v.MainView.SetStatusErr(first)
	v.MainView.ShowError(msg)
}
