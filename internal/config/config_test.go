package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExample(t *testing.T) {
	path := filepath.Join("..", "..", "config.json.example")
	if _, err := os.Stat(path); err != nil {
		t.Skip("config.json.example not found")
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WowExe == "" {
		t.Fatal("expected wow_exe")
	}
	if len(cfg.Accounts) != 1 {
		t.Fatalf("accounts: got %d want 1", len(cfg.Accounts))
	}
	if len(cfg.Accounts[0].Servers) != 3 {
		t.Fatalf("servers: got %d want 3", len(cfg.Accounts[0].Servers))
	}
	if len(cfg.Accounts[0].Servers[0].Characters) != 10 {
		t.Fatalf("realm 1 characters: got %d want 10", len(cfg.Accounts[0].Servers[0].Characters))
	}
	if len(cfg.Accounts[0].Servers[1].Characters) != 0 {
		t.Fatal("realm 2 should have no characters")
	}
}

func TestValidateRequiresSomeCharacter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	err := os.WriteFile(path, []byte(`{
		"wow_exe": "C:\\Wow.exe",
		"ui": {"change_realm_client_x": 1, "change_realm_client_y": 1},
		"accounts": [{
			"username": "u",
			"password": "p",
			"servers": [
				{"name": "Empty", "realm_click_x": 1, "realm_click_y": 1, "characters": []}
			]
		}]
	}`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(path)
	if err == nil {
		t.Fatal("expected error when all realms have no characters")
	}
}

func TestValidateRequiresAccounts(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("expected error")
	}
}
