package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsValidSDKRoot_InvalidPath(t *testing.T) {
	if isValidSDKRoot("/nonexistent/path/that/does/not/exist") {
		t.Error("expected false for nonexistent path")
	}
}

func TestIsValidSDKRoot_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	if isValidSDKRoot(dir) {
		t.Error("expected false for empty directory")
	}
}

func TestIsValidSDKRoot_WithPlatformTools(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "platform-tools"), 0o750); err != nil {
		t.Fatal(err)
	}
	if !isValidSDKRoot(dir) {
		t.Error("expected true for directory with platform-tools")
	}
}

func TestIsValidSDKRoot_WithEmulator(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "emulator"), 0o750); err != nil {
		t.Fatal(err)
	}
	if !isValidSDKRoot(dir) {
		t.Error("expected true for directory with emulator")
	}
}

func TestDefaultAVDDirectory(t *testing.T) {
	dir := defaultAVDDirectory()
	if dir == "" {
		t.Fatal("expected non-empty AVD directory")
	}
	if filepath.Base(dir) != "avd" {
		t.Errorf("expected AVD directory to end with 'avd', got: %s", dir)
	}
}

func TestFindAVDManager_NotFound(t *testing.T) {
	dir := t.TempDir()
	result := findAVDManager(dir)
	if result != "" {
		t.Errorf("expected empty string for missing avdmanager, got: %s", result)
	}
}

func TestFindAVDManager_ModernPath(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "cmdline-tools", "latest", "bin")
	if err := os.MkdirAll(binDir, 0o750); err != nil {
		t.Fatal(err)
	}

	avdmPath := filepath.Join(binDir, "avdmanager")
	if err := os.WriteFile(avdmPath, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result := findAVDManager(dir)
	if result != avdmPath {
		t.Errorf("expected %s, got: %s", avdmPath, result)
	}
}

func TestFindSDKRoot_FromEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "platform-tools"), 0o750); err != nil {
		t.Fatal(err)
	}

	// Use t.Setenv so testing framework handles save/restore automatically.
	t.Setenv("ANDROID_HOME", dir)

	root := findSDKRoot()
	if root != dir {
		t.Errorf("expected %s, got: %s", dir, root)
	}
}

func TestDefaultSDKPaths_NotEmpty(t *testing.T) {
	paths := defaultSDKPaths()
	if len(paths) == 0 {
		t.Error("expected at least one default SDK path")
	}
}
