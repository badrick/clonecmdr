package presenter

import (
	"time"

	"clonecmdr/internal/model"
)

const (
	// LocalRemote is the remote option for the local filesystem; parentheses are not allowed in rclone remote names.
	LocalRemote = "(local)"

	// RunStatusIncomplete is shown for runs still marked running although the pair is not running, e.g. after a crash.
	RunStatusIncomplete model.RunStatus = "incomplete"
)

var PairModes = modeNames(model.Modes)

// Main

type PairItem struct {
	ID          string
	Name        string
	Mode        string
	Source      string
	Target      string
	Schedule    string // cron expression, "" when disabled
	NextRun     string
	LastRun     string          // "" = never
	LastType    string          // "run" | "dry-run"
	LastTrigger string          // "manual" | "scheduled"
	LastStatus  model.RunStatus // "" = never
	NextRunAt   time.Time       // zero when not scheduled
	LastRunAt   time.Time       // zero when never run
	Running     bool
}

type MainView interface {
	ShowPairs(items []PairItem)
	SetRcloneStatus(ok bool, text string)
	SetStatus(msg string)
	SetStatusOK(msg string)
	SetStatusErr(msg string)
	ShowError(msg string)
	ShowInfo(title, msg string)
	Confirm(title, msg, confirmLabel string, onYes func())
	ShowUpdate(version, notes string, onUpdate func()) // notes are Markdown
}

// Pair

type PairForm struct {
	Name         string
	Mode         string
	SourceRemote string
	SourcePath   string
	TargetRemote string
	TargetPath   string
	Flags        string // one flag per line, e.g. "--transfers 8"
	Includes     string // one pattern per line
	Excludes     string // one pattern per line
	Resync       bool
}

type PairView interface {
	SetRemotes(remotes []string)
	SetForm(form PairForm)
	SetResyncEnabled(enabled bool)
	SetResyncChecked(checked bool)
	ShowValidation(msg string)          // "" clears
	ShowOutput(title string) OutputView // opens a dialog with a fresh output view; call on the UI thread
	Close()
}

// Output

type OutputView interface {
	Append(lines string) // complete lines, without trailing newline
	Done(summary string)
}

// Log

type LogItem struct {
	Started   string // "2026-12-10 02:00:00"
	Completed string // "" while running or when interrupted
	Trigger   string // "manual" | "scheduled"
	Type      string // "run" | "dry-run"
	Status    model.RunStatus
}

type LogView interface {
	ShowEntries(items []LogItem)
	ShowContent(text string)
}

// Schedule

type ScheduleForm struct {
	Cron    string
	Enabled bool
}

type ScheduleView interface {
	SetForm(form ScheduleForm)
	ShowPreview(lines []string) // next runs or an error
	Close()
}

// Settings

type SettingsForm struct {
	LogRetention string
	Theme        string // ui theme mode
	CheckUpdates bool   // check for updates at startup
	Scale        int    // ui scale in percent; 100 = default
}

type SettingsView interface {
	SetForm(form SettingsForm)
	ShowValidation(msg string)
	OpenFolder(path string) error
	ApplyTheme(mode string)
	ApplyScale(percent int)
	Close()
}

func modeNames(modes []model.Mode) []string {
	names := make([]string, len(modes))
	for i, m := range modes {
		names[i] = string(m)
	}
	return names
}
