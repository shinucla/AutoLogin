//go:build windows

package wow

import "golang.org/x/sys/windows"

var (
	user32            = windows.NewLazySystemDLL("user32.dll")
	procSetForeground = user32.NewProc("SetForegroundWindow")
	procFindWindowW   = user32.NewProc("FindWindowW")
	procEnumWindows   = user32.NewProc("EnumWindows")
	procGetWindowTextW = user32.NewProc("GetWindowTextW")
	procKeybdEvent      = user32.NewProc("keybd_event")
	procMouseEvent      = user32.NewProc("mouse_event")
	procClientToScreen  = user32.NewProc("ClientToScreen")
	procSetCursorPos    = user32.NewProc("SetCursorPos")
	procGetCursorPos    = user32.NewProc("GetCursorPos")
	procScreenToClient  = user32.NewProc("ScreenToClient")
)
