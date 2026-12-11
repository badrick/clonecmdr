//go:build !windows

package ui

// maximizeHWND is a no-op; Fyne has no maximize API outside the Windows native handle.
func maximizeHWND(uintptr) {}

func foregroundHWND(uintptr) {}
