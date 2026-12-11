package presenter

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"clonecmdr/internal/model"
)

type PairPresenter struct {
	rclone  model.Rclone
	pairs   *model.PairStore
	runs    *model.RunService
	onSaved func(name string)

	id   string // "" = new pair
	view PairView
}

func NewPairPresenter(rclone model.Rclone, pairs *model.PairStore, runs *model.RunService, id string, onSaved func(name string)) *PairPresenter {
	return &PairPresenter{rclone: rclone, pairs: pairs, runs: runs, id: id, onSaved: onSaved}
}

func (p *PairPresenter) Title() string {
	if p.id == "" {
		return "Add pair"
	}
	return "Edit pair"
}

func (p *PairPresenter) Attach(view PairView) {
	p.view = view
	form := PairForm{Mode: string(model.ModeSync), SourceRemote: LocalRemote, TargetRemote: LocalRemote}
	if p.id != "" {
		pair, err := p.pairs.Get(p.id)
		if err != nil {
			view.ShowValidation(fmt.Sprintf("Could not load pair: %v", err))
		} else {
			form = toForm(pair)
		}
	}
	view.SetRemotes(withRemotes(nil, form))
	view.SetForm(form)
	view.SetResyncEnabled(form.Mode == string(model.ModeBisync))
	go p.loadRemotes(form)
}

func (p *PairPresenter) OnModeChanged(mode string) {
	bisync := mode == string(model.ModeBisync)
	p.view.SetResyncEnabled(bisync)
	// a new bisync pair cannot run (not even dry-run) without --resync
	if bisync && p.id == "" {
		p.view.SetResyncChecked(true)
	}
}

func (p *PairPresenter) OnDryRun(form PairForm) {
	pair, err := toPair(form)
	if err != nil {
		p.view.ShowValidation(err.Error())
		return
	}
	p.view.ShowValidation("")
	pair.ID = p.id
	out := NewOutputPresenter()
	out.Attach(p.view.ShowOutput("Dry-run: " + pair.Name))
	go func() {
		out.Finish(p.runs.RunDraft(context.Background(), pair, out))
	}()
}

func (p *PairPresenter) OnSave(form PairForm) {
	pair, err := toPair(form)
	if err != nil {
		p.view.ShowValidation(err.Error())
		return
	}
	if p.id != "" {
		existing, err := p.pairs.Get(p.id)
		if err != nil {
			p.view.ShowValidation(fmt.Sprintf("Could not load pair: %v", err))
			return
		}
		pair.ID = existing.ID
		pair.Schedule = existing.Schedule
	}
	if _, err := p.pairs.Save(pair); err != nil {
		p.view.ShowValidation(fmt.Sprintf("Could not save pair: %v", err))
		return
	}
	p.onSaved(pair.Name)
	p.view.Close()
}

func (p *PairPresenter) loadRemotes(form PairForm) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	remotes, err := p.rclone.ListRemotes(ctx)
	if err != nil {
		p.view.ShowValidation(fmt.Sprintf("Could not list rclone remotes: %v", err))
		return
	}
	p.view.SetRemotes(withRemotes(remotes, form))
}

// withRemotes returns LocalRemote, the given remotes and any remote used by the form that is missing.
func withRemotes(remotes []string, form PairForm) []string {
	list := append([]string{LocalRemote}, remotes...)
	for _, r := range []string{form.SourceRemote, form.TargetRemote} {
		if r != "" && !slices.Contains(list, r) {
			list = append(list, r)
		}
	}
	return list
}

func toForm(pair model.Pair) PairForm {
	return PairForm{
		Name:         pair.Name,
		Mode:         string(pair.Mode),
		SourceRemote: remoteName(pair.Source),
		SourcePath:   pair.Source.Path,
		TargetRemote: remoteName(pair.Target),
		TargetPath:   pair.Target.Path,
		Flags:        strings.Join(pair.Flags, "\n"),
		Includes:     strings.Join(pair.Includes, "\n"),
		Excludes:     strings.Join(pair.Excludes, "\n"),
		Resync:       pair.Resync,
	}
}

func toPair(form PairForm) (model.Pair, error) {
	name := strings.TrimSpace(form.Name)
	if name == "" {
		return model.Pair{}, errors.New("Name is required.")
	}
	mode := model.Mode(form.Mode)
	if !mode.Valid() {
		return model.Pair{}, errors.New("Choose a mode.")
	}
	source, err := toEndpoint("Source", form.SourceRemote, form.SourcePath)
	if err != nil {
		return model.Pair{}, err
	}
	target, err := toEndpoint("Target", form.TargetRemote, form.TargetPath)
	if err != nil {
		return model.Pair{}, err
	}
	if source == target {
		return model.Pair{}, errors.New("Source and target must differ.")
	}
	flags, err := linesToFlags(form.Flags)
	if err != nil {
		return model.Pair{}, err
	}
	return model.Pair{
		Name:     name,
		Mode:     mode,
		Source:   source,
		Target:   target,
		Flags:    flags,
		Includes: nonEmptyLines(form.Includes),
		Excludes: nonEmptyLines(form.Excludes),
		Resync:   form.Resync && mode == model.ModeBisync,
	}, nil
}

func toEndpoint(label, remote, path string) (model.Endpoint, error) {
	path = strings.TrimSpace(path)
	if remote == "" || remote == LocalRemote {
		if path == "" {
			return model.Endpoint{}, fmt.Errorf("%s folder is required.", label)
		}
		return model.Endpoint{Path: path}, nil
	}
	return model.Endpoint{Remote: remote, Path: path}, nil
}

func remoteName(e model.Endpoint) string {
	if e.Remote == "" {
		return LocalRemote
	}
	return e.Remote
}

// linesToFlags validates the flag lines; each line is one flag with an optional value.
func linesToFlags(text string) ([]string, error) {
	lines := nonEmptyLines(text)
	for _, line := range lines {
		if !strings.HasPrefix(line, "-") {
			return nil, fmt.Errorf("Flag line %q must start with \"-\".", line)
		}
		for _, f := range strings.Fields(line) {
			name, _, _ := strings.Cut(f, "=")
			if name == "--dry-run" || name == "-n" || name == "--resync" {
				return nil, fmt.Errorf("%s is set by clonecmdr, remove it from the flags.", name)
			}
		}
	}
	return lines, nil
}

func nonEmptyLines(text string) []string {
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}
