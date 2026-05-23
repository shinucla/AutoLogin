//go:build windows

package wow

// Virtual-key codes (WinUser.h).
const (
	vkReturn = 0x0D
	vkTab    = 0x09
	vkShift  = 0x10
	vkUp     = 0x26
	vkDown   = 0x28
	vkSpace  = 0x20
	vkA      = 0x41
	vk0      = 0x30
	vkOEMPeriod = 0xBE
	vkOEMMinus  = 0xBD
	vkOEM2      = 0xBF // / and ? (US keyboard)
)
