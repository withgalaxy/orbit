package dev_server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cameron-webmatter/orbit/config"
)

func TestNew(t *testing.T) {
	cfg := config.DefaultConfig()
	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	if srv.Config == nil {
		t.Error("expected config")
	}
	if srv.HMR == nil {
		t.Error("expected HMR server")
	}
	if srv.Plugins == nil {
		t.Error("expected plugin container")
	}
}

func TestNewWithNilConfig(t *testing.T) {
	srv, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	if srv.Config.Server.Port != 5173 {
		t.Error("should use default config")
	}
}

func TestServeStatic(t *testing.T) {
	dir := t.TempDir()

	publicDir := filepath.Join(dir, "public")
	if err := os.Mkdir(publicDir, 0755); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(publicDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.PublicDir = publicDir

	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	req := httptest.NewRequest("GET", "/test.txt", nil)
	rec := httptest.NewRecorder()

	srv.serveStatic(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "hello" {
		t.Errorf("expected 'hello', got %s", rec.Body.String())
	}
}

func TestServeStatic_NotFound(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.PublicDir = t.TempDir()

	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	req := httptest.NewRequest("GET", "/nonexistent.txt", nil)
	rec := httptest.NewRecorder()

	srv.serveStatic(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestClose(t *testing.T) {
	srv, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := srv.Close(); err != nil {
		t.Error(err)
	}
}

func TestWatchFiles(t *testing.T) {
	dir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Root = dir
	cfg.HMR.Enabled = true

	srv, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	srv.HMR.Start()
	go srv.watchFiles()

	time.Sleep(50 * time.Millisecond)

	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	time.Sleep(200 * time.Millisecond)
}
