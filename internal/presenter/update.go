package presenter

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"clonecmdr/internal/model"
)

const (
	updateCheckTimeout    = 15 * time.Second
	updateDownloadTimeout = 5 * time.Minute
)

// CheckForUpdate looks up the latest release in the background and offers a newer one.
// manual reports errors and "no update" to the user; the startup check only logs them.
func (p *MainPresenter) CheckForUpdate(manual bool) {
	if manual {
		p.view.SetStatus("Checking for updates...")
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
		defer cancel()
		release, err := model.LatestRelease(ctx)
		if err != nil {
			if manual {
				p.view.ShowError(fmt.Sprintf("Could not check for updates: %v", err))
			} else {
				slog.Error("check for update failed", "err", err)
			}
			return
		}
		if release.AssetURL == "" || !model.NewerVersion(p.version, release.Version) {
			slog.Info("no update available", "version", p.version, "latest", release.Version)
			if manual {
				p.view.SetStatusOK("clonecmdr is up to date.")
				p.view.ShowInfo("No update available", fmt.Sprintf("clonecmdr is up to date (current: %s, latest: %s).", p.version, release.Version))
			}
			return
		}
		slog.Info("update available", "version", p.version, "latest", release.Version)
		if manual {
			p.view.SetStatus(fmt.Sprintf("clonecmdr %s is available.", release.Version))
		}
		p.view.ShowUpdate(release.Version, release.Notes, func() { p.installUpdate(release) })
	}()
}

// installUpdate replaces the executable with release and restarts the app.
func (p *MainPresenter) installUpdate(release model.Release) {
	p.view.SetStatus(fmt.Sprintf("Downloading clonecmdr %s...", release.Version))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), updateDownloadTimeout)
		defer cancel()
		if err := model.InstallUpdate(ctx, release); err != nil {
			p.view.ShowError(fmt.Sprintf("Update to %s failed: %v", release.Version, err))
			return
		}
		slog.Info("update installed, restarting", "version", release.Version)
		p.view.SetStatusOK(fmt.Sprintf("clonecmdr %s installed, restarting...", release.Version))
		p.quit(true)
	}()
}
