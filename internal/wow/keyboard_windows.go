//go:build windows

package wow

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const keyeventfKeyup = 0x0002

type keyboard struct {
	hwnd windows.Handle
}

func findWindowByTitle(title string) (windows.Handle, error) {
	ptr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	r0, _, err := procFindWindowW.Call(0, uintptr(unsafe.Pointer(ptr)))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return 0, err
		}
		return 0, windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return windows.Handle(r0), nil
}

func (k *keyboard) focus() error {
	r0, _, err := procSetForeground.Call(uintptr(k.hwnd))
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
		return windows.ERROR_INVALID_WINDOW_HANDLE
	}
	return nil
}

func (k *keyboard) typeText(text string, delay time.Duration) error {
	if err := k.focus(); err != nil {
		return err
	}
	waitPreAction()
	for _, r := range text {
		if err := pressRune(r); err != nil {
			return err
		}
		time.Sleep(delay)
	}
	return nil
}

func pressRune(r rune) error {
	vk, shift := charToVK(r)
	if shift {
		if err := keyDown(vkShift); err != nil {
			return err
		}
	}
	if err := tapVK(vk); err != nil {
		if shift {
			_ = keyUp(vkShift)
		}
		return err
	}
	if shift {
		return keyUp(vkShift)
	}
	return nil
}

func charToVK(r rune) (byte, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return byte(vkA + (r - 'a')), false
	case r >= 'A' && r <= 'Z':
		return byte(vkA + (r - 'A')), true
	case r >= '0' && r <= '9':
		return byte(vk0 + (r - '0')), false
	case r == '@':
		return byte(vk0 + 2), true
	case r == '/':
		return vkOEM2, false
	case r == '.':
		return vkOEMPeriod, false
	case r == '-':
		return vkOEMMinus, false
	case r == '_':
		return vkOEMMinus, true
	default:
		return byte(r), false
	}
}

func tapVK(vk byte) error {
	if err := keyDown(vk); err != nil {
		return err
	}
	return keyUp(vk)
}

func keyDown(vk byte) error {
	return keybd(vk, 0)
}

func keyUp(vk byte) error {
	return keybd(vk, keyeventfKeyup)
}

func keybd(vk byte, flags uint32) error {
	r0, _, err := procKeybdEvent.Call(uintptr(vk), 0, uintptr(flags), 0)
	if r0 == 0 {
		if err != nil && err.Error() != "The operation completed successfully." {
			return err
		}
	}
	return nil
}

func pressSpecial(vk byte, delay time.Duration) error {
	waitPreAction()
	if err := tapVK(vk); err != nil {
		return err
	}
	time.Sleep(delay)
	return nil
}
