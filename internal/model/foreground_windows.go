package model

import "syscall"

const asfwAny = ^uintptr(0)

var procAllowSetForegroundWindow = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")

// AllowForeground lets another process take the foreground, which Windows only allows the active process.
func AllowForeground() {
	procAllowSetForegroundWindow.Call(asfwAny)
}
