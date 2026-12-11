package presenter

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"clonecmdr/internal/model"
)

type SettingsPresenter struct {
	settings  *model.SettingsStore
	pairs     *model.PairStore
	logs      *model.LogStore
	configDir     string
	onSaved       func()
	onCheckUpdate func()

	savedTheme string
	view       SettingsView
}

func NewSettingsPresenter(settings *model.SettingsStore, pairs *model.PairStore, logs *model.LogStore, configDir string, onSaved, onCheckUpdate func()) *SettingsPresenter {
	return &SettingsPresenter{settings: settings, pairs: pairs, logs: logs, configDir: configDir, onSaved: onSaved, onCheckUpdate: onCheckUpdate}
}

func (p *SettingsPresenter) Attach(view SettingsView) {
	p.view = view
	st, err := p.settings.Load()
	if err != nil {
		view.ShowValidation(fmt.Sprintf("Could not load settings: %v", err))
	}
	p.savedTheme = st.Theme
	view.SetForm(SettingsForm{LogRetention: strconv.Itoa(st.LogRetention), Theme: st.Theme, CheckUpdates: !st.DisableUpdateCheck})
}

func (p *SettingsPresenter) OnSave(form SettingsForm) {
	n, err := strconv.Atoi(strings.TrimSpace(form.LogRetention))
	if err != nil || n < 0 {
		p.view.ShowValidation("Log retention must be a whole number >= 0 (0 = keep all).")
		return
	}
	if err := p.settings.Save(model.Settings{LogRetention: n, Theme: form.Theme, DisableUpdateCheck: !form.CheckUpdates}); err != nil {
		p.view.ShowValidation(fmt.Sprintf("Could not save settings: %v", err))
		return
	}
	p.savedTheme = form.Theme
	p.onSaved()
	if err := p.pruneAll(n); err != nil {
		p.view.ShowValidation(fmt.Sprintf("Settings saved, but old logs could not be removed: %v", err))
		return
	}
	p.view.Close()
}

// OnCancel restores the saved theme, since the view previews theme changes before saving.
func (p *SettingsPresenter) OnCancel() {
	p.view.ApplyTheme(p.savedTheme)
	p.view.Close()
}

func (p *SettingsPresenter) OnCheckUpdate() {
	p.onCheckUpdate()
}

// OnOpenConfigFolder opens the config dir, which holds the settings, clonecmdr.log and the run logs.
func (p *SettingsPresenter) OnOpenConfigFolder() {
	if err := p.view.OpenFolder(p.configDir); err != nil {
		p.view.ShowValidation(fmt.Sprintf("Could not open %s: %v", p.configDir, err))
	}
}

func (p *SettingsPresenter) pruneAll(keep int) error {
	pairs, err := p.pairs.List()
	if err != nil {
		return err
	}
	var errs []error
	for _, pair := range pairs {
		errs = append(errs, p.logs.Prune(pair.ID, keep))
	}
	return errors.Join(errs...)
}
