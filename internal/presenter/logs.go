package presenter

import (
	"fmt"

	"clonecmdr/internal/model"
)

type LogPresenter struct {
	logs   *model.LogStore
	runs   *model.RunService
	pairID string
	title  string

	entries []model.LogEntry
	view    LogView
}

func NewLogPresenter(logs *model.LogStore, runs *model.RunService, pair model.Pair) *LogPresenter {
	return &LogPresenter{logs: logs, runs: runs, pairID: pair.ID, title: "Logs: " + pair.Name}
}

func (p *LogPresenter) Title() string {
	return p.title
}

func (p *LogPresenter) PairID() string {
	return p.pairID
}

func (p *LogPresenter) Attach(view LogView) {
	p.view = view
	p.OnRefresh()
}

func (p *LogPresenter) OnRefresh() {
	entries, err := p.logs.List(p.pairID)
	if err != nil {
		p.entries = nil
		p.view.ShowEntries(nil)
		p.view.ShowContent(fmt.Sprintf("Could not list logs: %v", err))
		return
	}
	p.entries = entries
	// only the newest running entry can really be in progress
	live := p.runs.IsRunning(p.pairID)
	items := make([]LogItem, len(entries))
	for i, e := range entries {
		status := e.Status
		if status == model.RunStatusRunning {
			if !live {
				status = RunStatusIncomplete
			}
			live = false
		}
		items[i] = LogItem{Started: e.Started.Format(logTimeLayout), Trigger: string(e.Trigger), Type: string(e.Type), Status: status}
		if !e.Ended.IsZero() {
			items[i].Completed = e.Ended.Format(logTimeLayout)
		}
	}
	p.view.ShowEntries(items)
	if len(items) == 0 {
		p.view.ShowContent("")
	}
}

func (p *LogPresenter) OnSelect(i int) {
	if i < 0 || i >= len(p.entries) {
		return
	}
	entry := p.entries[i]
	go func() {
		text, err := p.logs.Read(entry)
		if err != nil {
			text = fmt.Sprintf("Could not read log: %v", err)
		}
		p.view.ShowContent(cleanText(text))
	}()
}
