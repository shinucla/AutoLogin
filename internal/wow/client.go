package wow

import (
	"time"

	"github.com/shin/autologin/internal/config"
)

// Client launches WoW and drives the login → enter world → logout flow.
type Client interface {
	Launch(exePath string) error
	WaitForWindow(title string, timeout time.Duration) error
	Login(username, password string, timing config.Timing) error
	PressEnter(timing config.Timing) error
	SelectRealmAndCharacter(srv config.Server, char config.Character, ui config.UI, timing config.Timing) error
	SelectCharacter(char config.Character, timing config.Timing) error
	AfterEnterWorld(timing config.Timing) error
	Logout(char config.Character, timing config.Timing) error
	CaptureCursorClient() (x, y int, err error)
	Close() error
}
