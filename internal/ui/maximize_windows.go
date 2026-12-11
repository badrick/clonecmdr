package ui

import "syscall"

const (
	swMaximize = 3
	swRestore  = 9
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procShowWindow          = user32.NewProc("ShowWindow")
	procIsIconic            = user32.NewProc("IsIconic")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

func maximizeHWND(hwnd uintptr) {
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swMaximize)
	}
}

// foregroundHWND restores a minimized window and brings it to the front.
func foregroundHWND(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}
	procSetForegroundWindow.Call(hwnd)
}
