//go:build !linux

package model

func InstallDesktopEntry([]byte) error { return nil }
