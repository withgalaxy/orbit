package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Root != "." {
		t.Errorf("expected root '.', got %s", cfg.Root)
	}
	if cfg.Server.Port != 5173 {
		t.Errorf("expected port 5173, got %d", cfg.Server.Port)
	}
	if !cfg.HMR.Enabled {
		t.Error("expected HMR enabled")
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "orbit.toml")

	content := `
root = "src"
base = "/app"

[server]
port = 3000
host = "0.0.0.0"

[hmr]
enabled = true
path = "/__ws"
`
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Root != "src" {
		t.Errorf("expected root 'src', got %s", cfg.Root)
	}
	if cfg.Base != "/app" {
		t.Errorf("expected base '/app', got %s", cfg.Base)
	}
	if cfg.Server.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Server.Port)
	}
	if cfg.HMR.Path != "/__ws" {
		t.Errorf("expected HMR path '/__ws', got %s", cfg.HMR.Path)
	}
}

func TestLoadConfigNotFound(t *testing.T) {
	cfg, err := LoadConfig("nonexistent.toml")
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Server.Port != 5173 {
		t.Error("should return default config when file not found")
	}
}

func TestSaveConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "orbit.toml")

	cfg := DefaultConfig()
	cfg.Root = "app"
	cfg.Server.Port = 8080

	if err := cfg.SaveConfig(cfgPath); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Root != "app" {
		t.Errorf("expected root 'app', got %s", loaded.Root)
	}
	if loaded.Server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", loaded.Server.Port)
	}
}
