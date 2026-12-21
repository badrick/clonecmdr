package main

import (
	"flag"
	"log"
	"log/slog"

	"clonecmdr/internal/ipc"
	"clonecmdr/internal/model"
	"clonecmdr/internal/presenter"
	"clonecmdr/internal/service"
	"clonecmdr/internal/ui"
)

// version is set by the Makefile via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	uiMode := flag.Bool("ui", false, "run the UI process (started by the service)")
	trayOnly := flag.Bool("tray", false, "start the service in the tray without opening the UI")
	flag.Parse()

	paths, err := model.DefaultPaths()
	if err != nil {
		log.Fatal(err)
	}
	proc := "service"
	if *uiMode {
		proc = "ui"
	}
	if appLog, err := model.OpenAppLog(paths.AppLogFile, proc); err != nil {
		slog.Error("could not open app log, logging to stderr only", "err", err)
	} else {
		defer appLog.Close()
	}

	if *uiMode {
		runUI(paths)
		return
	}
	runService(paths, !*trayOnly)
}

func runService(paths model.Paths, openUI bool) {
	model.AllowForeground()
	if err := ipc.SendShow(paths.InstanceSocket); err == nil {
		slog.Info("clonecmdr already running, asked it to show the UI")
		return
	}
	ln, err := ipc.Listen(paths.InstanceSocket)
	if err != nil {
		slog.Error("could not open the instance socket", "err", err)
		return
	}
	slog.Info("clonecmdr started", "version", version, "config", paths.ConfigDir)
	service.New(paths, ln, version).Run(openUI)
}

func runUI(paths model.Paths) {
	client, err := ipc.Dial(paths.InstanceSocket)
	if err != nil {
		slog.Error("could not connect to the clonecmdr service", "err", err)
		return
	}
	settings := model.NewSettingsStore(paths.SettingsFile)
	mainPresenter := presenter.NewMainPresenter(presenter.Services{
		Rclone:    model.NewRclone(),
		Pairs:     model.NewPairStore(paths.PairsFile),
		Settings:  settings,
		UIState:   model.NewUIStateStore(paths.UIStateFile),
		Logs:      model.NewLogStore(paths.LogDir),
		Backend:   client,
		ConfigDir: paths.ConfigDir,
		Version:   version,
	})
	st, err := settings.Load()
	if err != nil {
		slog.Error("could not load settings", "err", err)
	}
	app := ui.NewApp(mainPresenter, version, st.Theme, st.Scale)
	client.OnShow(app.Show)
	client.OnConfirmQuit(func(int) {
		app.Show()
		mainPresenter.OnQuit()
	})
	client.OnClosed(app.Quit)
	client.OnUpdate(mainPresenter.OfferUpdate)
	mainPresenter.Start()
	app.Run()
	// the service has already exited and freed the socket; the new executable starts as service
	if app.RestartRequested() {
		if err := model.StartExecutable(); err != nil {
			slog.Error("could not restart after update", "err", err)
		}
	}
}
