// Package service is the tray process: it owns the scheduler and the runs and starts the UI process on demand.
package service

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/fyne-io/image/ico"

	"clonecmdr/internal/assets"
	"clonecmdr/internal/ipc"
	"clonecmdr/internal/model"
)

// UIFlag starts the executable as UI process.
const UIFlag = "--ui"

const updateCheckTimeout = 15 * time.Second

type Service struct {
	version   string
	settings  *model.SettingsStore
	runs      *model.RunService
	scheduler *model.Scheduler
	srv       *ipc.Server

	mu       sync.Mutex
	uiProc   *os.Process // UI process started by us and not yet exited
	quitting bool
}

// New creates the service on the already opened instance socket; version is compared with the latest release.
func New(paths model.Paths, ln net.Listener, version string) *Service {
	pairs := model.NewPairStore(paths.PairsFile)
	settings := model.NewSettingsStore(paths.SettingsFile)
	logs := model.NewLogStore(paths.LogDir)
	runs := model.NewRunService(model.NewRclone(), pairs, settings, logs)
	s := &Service{version: version, settings: settings, runs: runs, scheduler: model.NewScheduler(pairs, runs)}
	s.srv = ipc.NewServer(ln, pairs, runs, s.scheduler, ipc.ServerHandlers{Show: s.showUI, Quit: s.quit})
	return s
}

// Run serves the UI, schedules the pairs and runs the tray until Quit; openUI starts the UI right away.
func (s *Service) Run(openUI bool) {
	go s.srv.Serve()
	if err := s.srv.StartScheduler(); err != nil {
		slog.Error("some schedules could not be registered", "err", err)
	}
	go s.checkUpdate()
	go func() {
		if err := model.InstallDesktopEntry(assets.IconPNG); err != nil {
			slog.Error("could not install desktop entry", "err", err)
		}
	}()
	systray.Run(func() { s.setupTray(openUI) }, nil)
}

// checkUpdate cleans up after a previous update and offers a newer release to the UI; errors are only logged.
func (s *Service) checkUpdate() {
	if err := model.RemoveOldExecutable(); err != nil {
		slog.Error("could not remove old executable", "err", err)
	}
	if st, err := s.settings.Load(); err != nil || st.DisableUpdateCheck {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
	defer cancel()
	release, err := model.LatestRelease(ctx)
	if err != nil {
		slog.Error("check for update failed", "err", err)
		return
	}
	if release.AssetURL == "" || !model.NewerVersion(s.version, release.Version) {
		slog.Info("no update available", "version", s.version, "latest", release.Version)
		return
	}
	slog.Info("update available", "version", s.version, "latest", release.Version)
	s.srv.OfferUpdate(release)
}

func (s *Service) setupTray(openUI bool) {
	if icon, err := trayIcon(); err != nil {
		slog.Error("could not convert tray icon", "err", err)
	} else {
		systray.SetIcon(icon)
	}
	systray.SetTitle("clonecmdr")
	systray.SetTooltip("clonecmdr")
	systray.SetOnTapped(s.showUI)
	show := systray.AddMenuItem("Show", "")
	quit := systray.AddMenuItem("Shut down", "")
	go func() {
		for {
			select {
			case <-show.ClickedCh:
				s.showUI()
			case <-quit.ClickedCh:
				s.onTrayQuit()
			}
		}
	}()
	if openUI {
		s.showUI()
	}
}

// showUI raises the connected UI or starts a UI process.
func (s *Service) showUI() {
	model.AllowForeground()
	if s.srv.ShowUI() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uiProc != nil || s.quitting {
		// still starting up; it shows its window once ready
		return
	}
	exe, err := os.Executable()
	if err != nil {
		slog.Error("could not find executable to start the UI", "err", err)
		return
	}
	cmd := exec.Command(exe, UIFlag)
	if err := cmd.Start(); err != nil {
		slog.Error("could not start the UI", "err", err)
		return
	}
	s.uiProc = cmd.Process
	go func() {
		_ = cmd.Wait()
		s.mu.Lock()
		s.uiProc = nil
		s.mu.Unlock()
	}()
}

// onTrayQuit quits right away, or lets the UI confirm cancelling active runs.
func (s *Service) onTrayQuit() {
	n := s.runs.Active()
	if n == 0 {
		s.quit()
		return
	}
	model.AllowForeground()
	s.srv.ConfirmQuit(n)
	if !s.srv.UIConnected() {
		s.showUI()
	}
}

// quit cancels runs, frees the socket, tells the UI to exit and ends the tray loop.
func (s *Service) quit() {
	s.mu.Lock()
	if s.quitting {
		s.mu.Unlock()
		return
	}
	s.quitting = true
	s.mu.Unlock()
	slog.Info("clonecmdr service quitting")
	s.scheduler.Stop()
	s.runs.CancelAll()
	// a run leaves Active() only after rclone exited and its log is closed
	for i := 0; i < 50 && s.runs.Active() > 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	// close before Exit, so a UI restarting after an update finds the socket free
	_ = s.srv.Close()
	s.srv.Exit()
	systray.Quit()
}

// trayIcon returns the app icon in the format the platform tray expects.
func trayIcon() ([]byte, error) {
	if runtime.GOOS != "windows" {
		return assets.IconPNG, nil
	}
	img, _, err := image.Decode(bytes.NewReader(assets.IconPNG))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := ico.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
