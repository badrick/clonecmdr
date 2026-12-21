# <img src="internal/assets/Icon.png" alt="clonecmdr logo" width="40" align="top"> clonecmdr

A small desktop app written in Go with [Fyne](https://fyne.io) to manage and schedule [rclone](https://rclone.org) copy, sync and bisync jobs.
Runs on Windows and Linux, lives in the system tray and keeps your files in two places at once.

Built for my own needs and developed with AI assistance. Use it if it fits yours.

> [!WARNING]
> **First draft.** clonecmdr is still in an early stage and may contain bugs. It is only a front end for rclone: you need to know and understand how rclone works, especially `sync` and `bisync`, which delete files on the target. Always try a dry-run first and keep backups. You are responsible for the actions you run with this app; use at your own risk.

## Features

- **Pairs**: define source/target pairs (local path or any configured rclone remote) with mode `copy`, `sync` or `bisync`, extra rclone flags, includes and excludes
- **Run / dry-run**: start a pair manually and watch the live rclone output in a tab
- **Bisync resync**: mark a bisync pair for `--resync`; applied to the next real run, then reset
- **Schedules**: standard 5-field cron expressions (`0 2 * * *`) or descriptors (`@daily`, `@every 30m`), with a preview of the next runs. Runs missed during system sleep are caught up once after wake-up; a scheduled run is skipped if the previous one is still running
- **Run logs**: one log file per run with status, trigger and the exact rclone command; old logs are pruned per pair (configurable retention)
- **System tray**: a small background process owns the tray icon, the schedules and all runs; the window is a separate process that is started on demand and exits when closed, so the app uses little memory while it sits in the tray (see [Processes](#processes))
- **Single instance**: starting the app again brings the running window to the front (or opens it)
- **Themes**: several built-in color themes, selectable in the settings
- **Scale**: makes text and controls bigger or smaller (80–200 %), on top of the system scaling
- **Self-update**: checks the [GitHub releases](https://github.com/badrick/clonecmdr/releases) at startup (can be turned off in the settings) or on demand via *Check for updates*; shows the release notes, downloads the new version (sha256-verified) and restarts the app
- **Keyboard first**: press `F1` for all shortcuts and the settings

## Processes

clonecmdr runs as two processes of the same executable:

| Process | Started by | Does |
|---|---|---|
| tray service (`clonecmdr`) | you | tray icon, schedules, all rclone runs, update check at startup |
| window (`clonecmdr --ui`) | the service, via *Show* / tray click / starting the app again | pairs, settings, logs, live output of runs started in this window |

- Closing the window ends the window process only; running syncs continue in the service. Reopen it from the tray.
- *Shut down* in the window or in the tray ends both. With active runs you are asked first (shutting down from the tray opens the window for that).
- `clonecmdr --tray` starts only the service without opening the window, e.g. for autostart.
- The processes talk over the socket `clonecmdr.sock` in the config dir.
- **Linux**: the service creates `~/.local/share/applications/clonecmdr.desktop` (and its icon) at startup, so clonecmdr shows up in the app menu/search; launching it again opens the window. Closing the window shows a notification that the service keeps running. GNOME hides tray icons by default; install the *AppIndicator and KStatusNotifierItem Support* extension to see it.

### Autostart

Start the service with `--tray` at login, so schedules run without opening the window:

- **Windows**: press `Win+R`, enter `shell:startup`, and create a shortcut there with the target `"C:\path\to\clonecmdr.exe" --tray`.
- **Linux** (desktops following the XDG autostart spec): create `~/.config/autostart/clonecmdr.desktop`:

  ```ini
  [Desktop Entry]
  Type=Application
  Name=clonecmdr
  Exec=/path/to/clonecmdr --tray
  X-GNOME-Autostart-enabled=true
  ```

## Keyboard shortcuts

| Keys | Action |
|---|---|
| `F1` | Help & settings |
| `Ctrl+N` | Add pair |
| `↑` / `↓` | Move selection |
| `Enter` / `E` | Edit selected pair |
| `D` | Dry-run selected pair |
| `R` | Run selected pair |
| `L` | Logs of selected pair |
| `S` | Schedule of selected pair |
| `Delete` | Delete selected pair |
| `Ctrl+W` | Close active tab |
| `Esc` | Cancel dialog |

## Rclone flags

Flags are picked with *Add flag…* from a list of common rclone flags with an explanation; values are checked before they are added (e.g. `--transfers 8`, `--max-size 100M`). Added flags are shown as badges and removed with `×`. Flags that do not fit the mode are highlighted and block saving; flags from older versions that are not in the list are highlighted and can only be removed.
Include and exclude patterns are added one at a time as badges.
`-v` is added unless you set `--log-level` yourself. `--dry-run` and `--resync` are controlled by the app.

## Files

Everything is stored in the user config dir (`%AppData%\clonecmdr` on Windows, `~/.config/clonecmdr` on Linux):

| File | Content |
|---|---|
| `pairs.json` | pairs and schedules |
| `settings.json` | theme, log retention and update check |
| `ui.json` | column widths and sort order |
| `logs/` | run logs |
| `clonecmdr.log` | app log of both processes, tagged `proc=service` / `proc=ui` (rotated at startup when larger than 5 MB) |
| `clonecmdr.sock` | socket between the tray service and the window |

The settings dialog has a button to open this folder.

## Updates

The update replaces the running executable in place, so its folder must be writable by the user (e.g. not `/usr/local/bin` or `C:\Program Files`); otherwise the update fails with an error and has to be installed manually.
The previous version is kept as `<executable>.old` and removed on the next start. Local builds (`VERSION=dev`) are never offered updates.

## Requirements

- [rclone](https://rclone.org/install/) in `PATH`, with your remotes configured (`rclone config`)

## Build

Requires Go, a C compiler and Fyne's build dependencies (see the [Dockerfile](Dockerfile)); Windows builds cross-compile with MinGW.

```sh
make linux     # bin/clonecmdr
make windows   # bin/clonecmdr.exe
make all       # both
```

UPX compression is off by default, since a packed executable is unpacked into private memory, which the tray service would pay for all the time; enable it with `SKIP_UPX=0` (needs `upx`). Set the version with `VERSION=1.2.3`.

Releases are built in CI with the `ghcr.io/badrick/clonecmdr-builder` image and published by semantic-release.
