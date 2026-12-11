package model

import (
	"os"
	"path/filepath"
)

type Paths struct {
	ConfigDir      string
	PairsFile      string
	SettingsFile   string
	UIStateFile    string
	LogDir         string
	AppLogFile     string
	InstanceSocket string
}

func DefaultPaths() (Paths, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	return newPaths(filepath.Join(base, "clonecmdr")), nil
}

func newPaths(dir string) Paths {
	return Paths{
		ConfigDir:      dir,
		PairsFile:      filepath.Join(dir, "pairs.json"),
		SettingsFile:   filepath.Join(dir, "settings.json"),
		UIStateFile:    filepath.Join(dir, "ui.json"),
		LogDir:         filepath.Join(dir, "logs"),
		AppLogFile:     filepath.Join(dir, "clonecmdr.log"),
		InstanceSocket: filepath.Join(dir, "clonecmdr.sock"),
	}
}
