package model

import "syscall"

const asfwAny = ^uintptr(0)

var procAllowSetForegroundWindow = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")

// allowForeground lets the running instance take the foreground, which Windows only allows the active process.
func allowForeground() {
	procAllowSetForegroundWindow.Call(asfwAny)
}
