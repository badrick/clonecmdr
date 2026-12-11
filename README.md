# clonecmdr

A small desktop app written in Go with [Fyne](https://fyne.io) to manage and schedule [rclone](https://rclone.org) copy, sync and bisync jobs.
Runs on Windows and Linux, lives in the system tray and keeps your files in two places at once.

Built for my own needs and developed with AI assistance. Use it if it fits yours.

## Features

- **Pairs**: define source/target pairs (local path or any configured rclone remote) with mode `copy`, `sync` or `bisync`, extra rclone flags, includes and excludes
- **Run / dry-run**: start a pair manually and watch the live rclone output in a tab
- **Bisync resync**: mark a bisync pair for `--resync`; applied to the next real run, then reset
- **Schedules**: standard 5-field cron expressions (`0 2 * * *`) or descriptors (`@daily`, `@every 30m`), with a preview of the next runs. Runs missed during system sleep are caught up once after wake-up; a scheduled run is skipped if the previous one is still running
- **Run logs**: one log file per run with status, trigger and the exact rclone command; old logs are pruned per pair (configurable retention)
- **System tray**: closing the window hides it to the tray; quit from the tray menu or the Quit button
- **Single instance**: starting the app again brings the running window to the front
- **Themes**: several built-in color themes, selectable in the settings
- **Keyboard first**: press `F1` for all shortcuts and the settings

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

Enter one flag per line; the value follows the first whitespace (`--transfers 8`, `--filter + *.jpg`).
`-v` is added unless you set a verbosity flag yourself. `--dry-run` and `--resync` are controlled by the app and rejected as flags; use the include/exclude fields for filters.

## Files

Everything is stored in the user config dir (`%AppData%\clonecmdr` on Windows, `~/.config/clonecmdr` on Linux):

| File | Content |
|---|---|
| `pairs.json` | pairs and schedules |
| `settings.json` | theme and log retention |
| `ui.json` | column widths and sort order |
| `logs/` | run logs |
| `clonecmdr.log` | app log (rotated at startup when larger than 5 MB) |

The settings dialog has a button to open this folder.

## Requirements

- [rclone](https://rclone.org/install/) in `PATH`, with your remotes configured (`rclone config`)

## Build

Requires Go, a C compiler and Fyne's build dependencies (see the [Dockerfile](Dockerfile)); Windows builds cross-compile with MinGW.

```sh
make linux     # bin/clonecmdr-linux
make windows   # bin/clonecmdr.exe
make all       # both
```

UPX compression is applied when `upx` is installed; skip it with `SKIP_UPX=1`. Set the version with `VERSION=1.2.3`.

Releases are built in CI with the `ghcr.io/badrick/clonecmdr-builder` image and published by semantic-release.
