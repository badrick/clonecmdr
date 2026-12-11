package ui

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"clonecmdr/internal/model"
	"clonecmdr/internal/ui/widgets"
)

// blueDotSvg matches theme.RadioButtonFillIcon in a fixed blue, since themes have no blue color name.
const blueDotSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle cx="12" cy="12" r="7" fill="#2196f3"/></svg>`

// Created once so unchanged cells are not repainted.
var (
	iconOK         = theme.NewSuccessThemedResource(theme.RadioButtonFillIcon())
	iconFailed     = theme.NewErrorThemedResource(theme.RadioButtonFillIcon())
	iconSkipped    = theme.NewWarningThemedResource(theme.RadioButtonFillIcon())
	iconIncomplete = theme.NewDisabledResource(theme.RadioButtonFillIcon())
	iconRunning    = fyne.NewStaticResource("blue-dot.svg", []byte(blueDotSvg))
)

// runningBlinkPeriod is one on/off cycle of the running icon.
const runningBlinkPeriod = time.Second

// runningIcons are the two blink phases of a running run's icon.
var runningIcons = [2]fyne.Resource{iconRunning, iconIncomplete}

// StatusTable is a DataTable whose icon columns show a run status dot; running dots blink.
type StatusTable struct {
	*widgets.DataTable
	// icons and running describe the current rows for the blink animation.
	icons      []fyne.Resource
	running    []bool
	blink      *fyne.Animation
	blinking   bool
	blinkPhase int
}

func newStatusTable(cfg widgets.DataTableConfig) *StatusTable {
	t := &StatusTable{DataTable: widgets.NewDataTable(cfg)}
	t.blink = &fyne.Animation{
		Duration:    runningBlinkPeriod,
		RepeatCount: fyne.AnimationRepeatForever,
		Curve:       fyne.AnimationLinear,
		Tick:        t.blinkTick,
	}
	t.ExtendBaseWidget(t)
	return t
}

// SetStatusRows replaces the rows; statuses holds one run status per row, "" shows no icon.
func (t *StatusTable) SetStatusRows(rows []widgets.DataRow, statuses []model.RunStatus) {
	icons := make([]fyne.Resource, len(rows))
	running := make([]bool, len(rows))
	for i, s := range statuses {
		switch s {
		case "":
		case model.RunStatusOK:
			icons[i] = iconOK
		case model.RunStatusFailed:
			icons[i] = iconFailed
		case model.RunStatusSkipped:
			icons[i] = iconSkipped
		case model.RunStatusRunning:
			running[i] = true
			icons[i] = runningIcons[t.blinkPhase]
		default:
			icons[i] = iconIncomplete
		}
		rows[i].Icon, rows[i].IconTooltip = icons[i], string(s)
	}
	t.icons, t.running = icons, running
	t.DataTable.SetRows(rows)

	anyRunning := slices.Contains(running, true)
	if anyRunning && !t.blinking {
		t.blink.Start()
	} else if !anyRunning && t.blinking {
		t.blink.Stop()
	}
	t.blinking = anyRunning
}

// blinkTick swaps the running icons at each half of the blink period.
func (t *StatusTable) blinkTick(progress float32) {
	phase := 0
	if progress >= 0.5 {
		phase = 1
	}
	if phase == t.blinkPhase {
		return
	}
	t.blinkPhase = phase
	for i, running := range t.running {
		if running {
			t.icons[i] = runningIcons[phase]
		}
	}
	t.DataTable.SetIcons(t.icons)
}
