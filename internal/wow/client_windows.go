//go:build windows

package wow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/shin/autologin/internal/config"
)

type winClient struct {
	cmd      *exec.Cmd
	kb       *keyboard
	launched bool
}

func NewClient() Client {
	return &winClient{}
}

func (c *winClient) Launch(exePath string) error {
	if _, err := os.Stat(exePath); err != nil {
		return fmt.Errorf("wow exe not found at %q: %w", exePath, err)
	}
	dir := filepath.Dir(exePath)
	c.cmd = exec.Command(exePath)
	c.cmd.Dir = dir
	c.cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("start wow: %w", err)
	}
	c.launched = true
	return nil
}

func (c *winClient) WaitForWindow(title string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		hwnd, err := findWindowByTitle(title)
		if err == nil {
			c.kb = &keyboard{hwnd: hwnd}
			return nil
		}
		lastErr = err
		if hwnd, err2 := findWindowTitleContains(title); err2 == nil {
			c.kb = &keyboard{hwnd: hwnd}
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	if lastErr != nil {
		return fmt.Errorf("wait for window %q: %w", title, lastErr)
	}
	return fmt.Errorf("wait for window %q: timed out after %s", title, timeout)
}

func (c *winClient) Login(username, password string, timing config.Timing) error {
	if c.kb == nil {
		return fmt.Errorf("window not ready")
	}
	time.Sleep(timing.BeforeLogin())
	delay := timing.KeyDelay()
	// typeText: focus → 1s → type (username action)
	if err := c.kb.typeText(username, delay); err != nil {
		return fmt.Errorf("type username: %w", err)
	}
	time.Sleep(timing.AfterUsername())
	// Tab → 1s → type password
	if err := pressSpecial(vkTab, delay); err != nil {
		return err
	}
	if err := c.kb.typeText(password, delay); err != nil {
		return fmt.Errorf("type password: %w", err)
	}
	time.Sleep(timing.AfterPassword())
	// ready → 1s → Enter
	if err := pressSpecial(vkReturn, delay); err != nil {
		return fmt.Errorf("submit login (Enter): %w", err)
	}
	time.Sleep(timing.AfterLoginSubmit())
	return nil
}

func (c *winClient) PressEnter(timing config.Timing) error {
	return pressSpecial(vkReturn, timing.KeyDelay())
}

func (c *winClient) clickChangeRealm(ui config.UI) error {
	if ui.ChangeRealmClientX <= 0 || ui.ChangeRealmClientY <= 0 {
		return fmt.Errorf("ui.change_realm_client_x/y must be set")
	}
	return c.kb.clickClient(ui.ChangeRealmClientX, ui.ChangeRealmClientY)
}

func (c *winClient) SelectRealmAndCharacter(srv config.Server, char config.Character, ui config.UI, timing config.Timing) error {
	if c.kb == nil {
		return fmt.Errorf("window not ready")
	}
	if err := c.clickChangeRealm(ui); err != nil {
		return fmt.Errorf("click Change Realm: %w", err)
	}
	time.Sleep(timing.AfterChangeRealmClick())
	if err := c.kb.doubleClickClient(srv.RealmClickX, srv.RealmClickY); err != nil {
		return fmt.Errorf("double-click realm %q: %w", srv.Name, err)
	}
	time.Sleep(timing.AfterRealmSelect())
	if err := c.kb.doubleClickClient(char.ClickX, char.ClickY); err != nil {
		return fmt.Errorf("double-click character %q: %w", char.Name, err)
	}
	return c.AfterEnterWorld(timing)
}

func (c *winClient) SelectCharacter(char config.Character, timing config.Timing) error {
	if c.kb == nil {
		return fmt.Errorf("window not ready")
	}
	if err := c.kb.doubleClickClient(char.ClickX, char.ClickY); err != nil {
		return fmt.Errorf("double-click character %q: %w", char.Name, err)
	}
	return c.AfterEnterWorld(timing)
}

func (c *winClient) AfterEnterWorld(timing config.Timing) error {
	time.Sleep(timing.AfterEnterWorld())
	return c.inGameActions(timing)
}

func (c *winClient) inGameActions(timing config.Timing) error {
	delay := timing.KeyDelay()
	for _, vk := range []byte{vkUp, vkDown, vkSpace} {
		if err := pressSpecial(vk, delay); err != nil {
			return err
		}
	}
	return nil
}

func (c *winClient) CaptureCursorClient() (int, int, error) {
	if c.kb == nil {
		return 0, 0, fmt.Errorf("window not ready")
	}
	return c.kb.captureCursorClient()
}

func (c *winClient) Logout(char config.Character, timing config.Timing) error {
	if c.kb == nil {
		return fmt.Errorf("window not ready")
	}
	delay := timing.KeyDelay()
	if err := c.kb.typeText("/logout", delay); err != nil {
		return fmt.Errorf("type /logout: %w", err)
	}
	if err := pressSpecial(vkReturn, delay); err != nil {
		return err
	}
	if d := char.LogoutDelay(); d > 0 {
		time.Sleep(d)
	}
	time.Sleep(timing.AfterLogout())
	return nil
}

func (c *winClient) Close() error {
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
		_, _ = c.cmd.Process.Wait()
	}
	c.cmd = nil
	c.kb = nil
	c.launched = false
	return nil
}
