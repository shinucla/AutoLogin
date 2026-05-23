//go:build windows

package wow

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	mouseeventfLeftDown = 0x0002
	mouseeventfLeftUp   = 0x0004
)

type point struct {
	X int32
	Y int32
}

func (k *keyboard) captureCursorClient() (int, int, error) {
	var screen point
	r0, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&screen)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return 0, 0, err
		}
		return 0, 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	client := point{X: screen.X, Y: screen.Y}
	r0, _, err = procScreenToClient.Call(uintptr(k.hwnd), uintptr(unsafe.Pointer(&client)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return 0, 0, err
		}
		return 0, 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return int(client.X), int(client.Y), nil
}

// moveCursorClient focuses the window and moves the cursor (pre-action for clicks).
func (k *keyboard) moveCursorClient(clientX, clientY int) error {
	if err := k.focus(); err != nil {
		return err
	}
	pt := point{X: int32(clientX), Y: int32(clientY)}
	r0, _, err := procClientToScreen.Call(uintptr(k.hwnd), uintptr(unsafe.Pointer(&pt)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
		return windows.ERROR_INVALID_WINDOW_HANDLE
	}
	if _, _, err := procSetCursorPos.Call(uintptr(pt.X), uintptr(pt.Y)); err != nil {
		if err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}

func (k *keyboard) clickAtCursor() error {
	if err := mouseButton(mouseeventfLeftDown); err != nil {
		return err
	}
	return mouseButton(mouseeventfLeftUp)
}

func (k *keyboard) clickClient(clientX, clientY int) error {
	if err := k.moveCursorClient(clientX, clientY); err != nil {
		return err
	}
	waitPreAction()
	return k.clickAtCursor()
}

func (k *keyboard) doubleClickClient(clientX, clientY int) error {
	if err := k.moveCursorClient(clientX, clientY); err != nil {
		return err
	}
	waitPreAction()
	if err := k.clickAtCursor(); err != nil {
		return err
	}
	time.Sleep(80 * time.Millisecond)
	return k.clickAtCursor()
}

func mouseButton(flags uint32) error {
	r0, _, err := procMouseEvent.Call(uintptr(flags), 0, 0, 0, 0)
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}
