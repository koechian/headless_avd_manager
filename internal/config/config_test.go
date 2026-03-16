package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.DefaultGPUMode != "auto" {
		t.Errorf("expected default GPU mode 'auto', got %q", cfg.DefaultGPUMode)
	}
	if cfg.DefaultHeadless {
		t.Error("expected DefaultHeadless to be false by default")
	}
}

func TestSaveAndLoad(t *testing.T) {
	// Override config dir to a temp directory.
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	if os.Getenv("XDG_CONFIG_HOME") != "" {
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	}

	cfg := &Config{
		SDKPath:         "/tmp/android-sdk",
		DefaultHeadless: true,
		DefaultGPUMode:  "host",
		DefaultNoAudio:  true,
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if loaded.SDKPath != cfg.SDKPath {
		t.Errorf("SDKPath: got %q, want %q", loaded.SDKPath, cfg.SDKPath)
	}
	if loaded.DefaultHeadless != cfg.DefaultHeadless {
		t.Errorf("DefaultHeadless: got %v, want %v", loaded.DefaultHeadless, cfg.DefaultHeadless)
	}
	if loaded.DefaultGPUMode != cfg.DefaultGPUMode {
		t.Errorf("DefaultGPUMode: got %q, want %q", loaded.DefaultGPUMode, cfg.DefaultGPUMode)
	}
	if loaded.DefaultNoAudio != cfg.DefaultNoAudio {
		t.Errorf("DefaultNoAudio: got %v, want %v", loaded.DefaultNoAudio, cfg.DefaultNoAudio)
	}
}

func TestLoad_FileNotExist(t *testing.T) {
	// Point config to a temp dir with no config file.
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error when config file missing, got: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil default config")
	}
}
