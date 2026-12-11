package main

import (
	"log"
	"log/slog"

	"clonecmdr/internal/model"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/ui"
)

// version is set by the Makefile via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	paths, err := model.DefaultPaths()
	if err != nil {
		log.Fatal(err)
	}
	if appLog, err := model.OpenAppLog(paths.AppLogFile); err != nil {
		slog.Error("could not open app log, logging to stderr only", "err", err)
	} else {
		defer appLog.Close()
	}
	inst, primary, err := model.AcquireInstance(paths.InstanceSocket)
	if err != nil {
		slog.Error("single-instance check failed, continuing", "err", err)
	} else if !primary {
		slog.Info("clonecmdr already running, activated it")
		return
	} else {
		defer inst.Close()
	}
	slog.Info("clonecmdr started", "version", version, "config", paths.ConfigDir)

	rclone := model.NewRclone()
	pairs := model.NewPairStore(paths.PairsFile)
	settings := model.NewSettingsStore(paths.SettingsFile)
	uiState := model.NewUIStateStore(paths.UIStateFile)
	logs := model.NewLogStore(paths.LogDir)
	runs := model.NewRunService(rclone, pairs, settings, logs)
	scheduler := model.NewScheduler(pairs, runs)

	mainPresenter := presenter.NewMainPresenter(presenter.Services{
		Rclone:    rclone,
		Pairs:     pairs,
		Settings:  settings,
		UIState:   uiState,
		Logs:      logs,
		Backend:   model.LocalBackend{Runs: runs, Scheduler: scheduler},
		ConfigDir: paths.ConfigDir,
		Version:   version,
	})
	st, err := settings.Load()
	if err != nil {
		slog.Error("could not load settings", "err", err)
	}
	app := ui.NewApp(mainPresenter, version, st.Theme)
	if inst != nil {
		inst.OnActivate(app.Show)
	}
	mainPresenter.Start()
	app.Run()
	if app.RestartRequested() {
		// free the instance socket first, else the new process would just activate this one
		if inst != nil {
			inst.Close()
		}
		if err := model.StartExecutable(); err != nil {
			slog.Error("could not restart after update", "err", err)
		}
	}
}
