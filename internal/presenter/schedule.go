package presenter

import (
	"fmt"
	"strings"

	"clonecmdr/internal/model"
)

type SchedulePresenter struct {
	pairs   *model.PairStore
	pair    model.Pair
	onSaved func(name string)

	view ScheduleView
}

func NewSchedulePresenter(pairs *model.PairStore, pair model.Pair, onSaved func(name string)) *SchedulePresenter {
	return &SchedulePresenter{pairs: pairs, pair: pair, onSaved: onSaved}
}

func (p *SchedulePresenter) Title() string {
	return "Schedule: " + p.pair.Name
}

func (p *SchedulePresenter) Attach(view ScheduleView) {
	p.view = view
	form := ScheduleForm{Cron: p.pair.Schedule.Cron, Enabled: p.pair.Schedule.Enabled}
	if form.Cron == "" {
		form.Cron = "0 2 * * *"
	}
	view.SetForm(form)
	p.OnChanged(form)
}

func (p *SchedulePresenter) OnChanged(form ScheduleForm) {
	runs, err := model.NextRuns(strings.TrimSpace(form.Cron), 5)
	if err != nil {
		p.view.ShowPreview([]string{fmt.Sprintf("Invalid cron expression: %v", err)})
		return
	}
	lines := []string{"Next runs:"}
	if !form.Enabled {
		lines = []string{"Next runs (schedule disabled):"}
	}
	for _, t := range runs {
		lines = append(lines, t.Format(nextRunLayout))
	}
	p.view.ShowPreview(lines)
}

func (p *SchedulePresenter) OnSave(form ScheduleForm) {
	expr := strings.TrimSpace(form.Cron)
	if form.Enabled {
		if err := model.ValidateCron(expr); err != nil {
			p.view.ShowPreview([]string{fmt.Sprintf("Invalid cron expression: %v", err)})
			return
		}
	}
	pair, err := p.pairs.Get(p.pair.ID)
	if err != nil {
		p.view.ShowPreview([]string{fmt.Sprintf("Could not load pair: %v", err)})
		return
	}
	pair.Schedule = model.Schedule{Cron: expr, Enabled: form.Enabled}
	if _, err := p.pairs.Save(pair); err != nil {
		p.view.ShowPreview([]string{fmt.Sprintf("Could not save schedule: %v", err)})
		return
	}
	p.onSaved(pair.Name)
	p.view.Close()
}
