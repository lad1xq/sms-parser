package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfiguration(t *testing.T) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("APP_ADDR", "127.0.0.1:18080")
	t.Setenv("LOG_PATH", "test.log")
	t.Setenv("EXTENSIONS_ENABLED", "false")
	c, err := loadConfig()
	if err != nil || c.Address != "127.0.0.1:18080" || c.LogPath != "test.log" || c.ExtensionsEnabled || c.ReadDuration <= 0 {
		t.Fatal(c, err)
	}
	t.Setenv("EXTENSIONS_ENABLED", "invalid")
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid boolean accepted")
	}
	t.Setenv("EXTENSIONS_ENABLED", "false")
	if err := os.WriteFile(path, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(); err == nil {
		t.Fatal("empty configuration accepted")
	}
	if err := os.WriteFile(path, []byte(`{`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.json"))
	if _, err := loadConfig(); err == nil {
		t.Fatal("missing file accepted")
	}
}
