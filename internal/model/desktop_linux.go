package model

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const desktopEntry = `[Desktop Entry]
Type=Application
Name=clonecmdr
Comment=Manage and schedule rclone copy, sync and bisync jobs
Exec=%s
Icon=clonecmdr
Categories=Utility;
StartupWMClass=clonecmdr
`

// InstallDesktopEntry writes the .desktop file and icon unless they are already up to date.
func InstallDesktopEntry(icon []byte) error {
	executable, err := executablePath()
	if err != nil {
		return err
	}
	dataDir := os.Getenv("XDG_DATA_HOME")
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataDir = filepath.Join(home, ".local", "share")
	}
	if err := writeIfChanged(filepath.Join(dataDir, "icons", "hicolor", "512x512", "apps", "clonecmdr.png"), icon); err != nil {
		return err
	}
	entry := fmt.Sprintf(desktopEntry, quoteExec(executable))
	return writeIfChanged(filepath.Join(dataDir, "applications", "clonecmdr.desktop"), []byte(entry))
}

// quoteExec quotes a path for the Exec key of a desktop entry.
func quoteExec(path string) string {
	r := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`)
	return `"` + r.Replace(path) + `"`
}

func writeIfChanged(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
