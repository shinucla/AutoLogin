package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCoordMinimal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	err := os.WriteFile(path, []byte(`{
		"wow_exe": "C:\\Wow.exe",
		"accounts": [{"username": "u", "password": "p", "servers": [{"name": "R", "characters": ["x"]}]}]
	}`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadCoord(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FirstAccount().Username != "u" {
		t.Fatal("username")
	}
}
