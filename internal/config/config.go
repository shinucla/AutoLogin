package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Timing struct {
	BeforeLoginSec         int `json:"before_login_sec"`
	AfterLaunchSec         int `json:"after_launch_sec"`
	AfterUsernameSec       int `json:"after_username_sec"`
	AfterPasswordSec         int `json:"after_password_sec"`
	AfterLoginSubmitSec      int `json:"after_login_submit_sec"`
	AfterChangeRealmClickSec int `json:"after_change_realm_click_sec"`
	AfterRealmSelectSec    int `json:"after_realm_select_sec"`
	AfterEnterWorldSec     int `json:"after_enter_world_sec"`
	AfterLogoutSec         int `json:"after_logout_sec"`
	KeyDelayMs             int `json:"key_delay_ms"`
	BetweenRunsSec         int `json:"between_runs_sec"`
}

func (t Timing) BeforeLogin() time.Duration         { return sec(t.BeforeLoginSec, 5) }
func (t Timing) AfterLaunch() time.Duration         { return sec(t.AfterLaunchSec, 20) }
func (t Timing) AfterUsername() time.Duration       { return sec(t.AfterUsernameSec, 2) }
func (t Timing) AfterPassword() time.Duration       { return sec(t.AfterPasswordSec, 2) }
func (t Timing) AfterLoginSubmit() time.Duration    { return sec(t.AfterLoginSubmitSec, 5) }
func (t Timing) AfterChangeRealmClick() time.Duration {
	return sec(t.AfterChangeRealmClickSec, 5)
}
func (t Timing) AfterRealmSelect() time.Duration    { return sec(t.AfterRealmSelectSec, 5) }
func (t Timing) AfterEnterWorld() time.Duration {
	return sec(t.AfterEnterWorldSec, 30)
}
func (t Timing) AfterLogout() time.Duration       { return sec(t.AfterLogoutSec, 12) }
func (t Timing) KeyDelay() time.Duration {
	return time.Duration(def(t.KeyDelayMs, 80)) * time.Millisecond
}
func (t Timing) BetweenRuns() time.Duration { return sec(t.BetweenRunsSec, 3) }

func sec(v, fallback int) time.Duration {
	if v <= 0 {
		v = fallback
	}
	return time.Duration(v) * time.Second
}

func def(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

// Character is a click target on the character-select screen.
type Character struct {
	Name          string `json:"name"`
	ClickX        int    `json:"click_x"`
	ClickY        int    `json:"click_y"`
	LogoutTimeSec int `json:"logouttime,omitempty"` // optional wait after /logout+Enter, before after_logout_sec
}

// LogoutDelay returns how long to wait after submitting /logout (zero if unset).
func (c Character) LogoutDelay() time.Duration {
	if c.LogoutTimeSec <= 0 {
		return 0
	}
	return time.Duration(c.LogoutTimeSec) * time.Second
}

func (c *Character) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var name string
		if err := json.Unmarshal(data, &name); err != nil {
			return err
		}
		c.Name = name
		return nil
	}
	type alias Character
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*c = Character(a)
	return nil
}

type Server struct {
	Name       string      `json:"name"`
	RealmClickX int        `json:"realm_click_x"`
	RealmClickY int        `json:"realm_click_y"`
	Characters []Character `json:"characters"`
}

type Account struct {
	Username string   `json:"username"`
	Password string   `json:"password"`
	Servers  []Server `json:"servers"`
}

// UI holds client-area click targets (pixels from top-left of the game window).
type UI struct {
	ChangeRealmClientX int `json:"change_realm_client_x"`
	ChangeRealmClientY int `json:"change_realm_client_y"`
}

type Config struct {
	WowExe      string    `json:"wow_exe"`
	WindowTitle string    `json:"window_title"`
	Timing      Timing    `json:"timing"`
	UI          UI        `json:"ui"`
	Accounts    []Account `json:"accounts"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.WowExe == "" {
		return fmt.Errorf("wow_exe is required")
	}
	if len(c.Accounts) == 0 {
		return fmt.Errorf("at least one account is required")
	}
	if c.UI.ChangeRealmClientX <= 0 || c.UI.ChangeRealmClientY <= 0 {
		return fmt.Errorf("ui.change_realm_client_x and ui.change_realm_client_y are required (both > 0)")
	}
	for i, acc := range c.Accounts {
		if acc.Username == "" {
			return fmt.Errorf("accounts[%d]: username is required", i)
		}
		if acc.Password == "" {
			return fmt.Errorf("accounts[%d]: password is required", i)
		}
		if len(acc.Servers) == 0 {
			return fmt.Errorf("accounts[%d]: at least one server is required", i)
		}
		for j, srv := range acc.Servers {
			if srv.Name == "" {
				return fmt.Errorf("accounts[%d].servers[%d]: name is required", i, j)
			}
			if srv.RealmClickX <= 0 || srv.RealmClickY <= 0 {
				return fmt.Errorf("accounts[%d].servers[%d]: realm_click_x and realm_click_y are required (both > 0)", i, j)
			}
			for k, ch := range srv.Characters {
				if ch.Name == "" {
					return fmt.Errorf("accounts[%d].servers[%d].characters[%d]: name is required", i, j, k)
				}
				if ch.ClickX <= 0 || ch.ClickY <= 0 {
					return fmt.Errorf("accounts[%d].servers[%d].characters[%q]: click_x and click_y are required (both > 0)", i, j, ch.Name)
				}
			}
		}
	}
	if c.WindowTitle == "" {
		c.WindowTitle = "World of Warcraft"
	}
	if c.TotalCharacters() == 0 {
		return fmt.Errorf("at least one character must be configured across all accounts and servers")
	}
	return nil
}

// TotalCharacters returns how many characters will be processed (non-empty server lists).
func (c *Config) TotalCharacters() int {
	n := 0
	for _, acc := range c.Accounts {
		for _, srv := range acc.Servers {
			n += len(srv.Characters)
		}
	}
	return n
}
