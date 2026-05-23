package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadCoord reads config for coordinate recording (no click targets required).
func LoadCoord(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.ValidateCoord(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) ValidateCoord() error {
	if c.WowExe == "" {
		return fmt.Errorf("wow_exe is required")
	}
	if len(c.Accounts) == 0 {
		return fmt.Errorf("at least one account is required")
	}
	acc := c.Accounts[0]
	if acc.Username == "" {
		return fmt.Errorf("accounts[0]: username is required")
	}
	if acc.Password == "" {
		return fmt.Errorf("accounts[0]: password is required")
	}
	if c.WindowTitle == "" {
		c.WindowTitle = "World of Warcraft"
	}
	return nil
}

// FirstAccount returns the account used for coord recording mode.
func (c *Config) FirstAccount() Account {
	return c.Accounts[0]
}
