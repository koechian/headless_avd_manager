// Package config manages persistent configuration for avdm.
//
// Configuration is stored as a JSON file at:
//
//	~/.config/avdm/config.json   (Linux/macOS)
//
// Settings can be overridden at runtime by environment variables or
// CLI flags. The zero value of Config is valid and safe to use.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	// configDirName is the name of the avdm config directory.
	configDirName = "avdm"

	// configFileName is the name of the configuration file.
	configFileName = "config.json"
)

// Config holds persistent user preferences for avdm.
type Config struct {
	// SDKPath overrides the auto-detected Android SDK root path.
	// Leave empty to use auto-detection (recommended).
	SDKPath string `json:"sdk_path,omitempty"`

	// DefaultHeadless controls whether new emulators launch without
	// a window by default.
	DefaultHeadless bool `json:"default_headless"`

	// DefaultGPUMode sets the default GPU mode for launched emulators.
	// Valid values: "auto", "host", "swiftshader_indirect", "off".
	DefaultGPUMode string `json:"default_gpu_mode,omitempty"`

	// DefaultNoAudio controls whether emulators launch with audio disabled.
	DefaultNoAudio bool `json:"default_no_audio"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		DefaultHeadless: false,
		DefaultGPUMode:  "auto",
		DefaultNoAudio:  false,
	}
}

// Load reads the configuration file from disk. If the file does not
// exist, a default configuration is returned without error.
func Load() (*Config, error) {
	path, err := configFilePath()
	if err != nil {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // path is constructed from os.UserConfigDir(), not user input
	if os.IsNotExist(err) {
		return DefaultConfig(), nil
	}
	if err != nil {
		return nil, err
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Save writes the configuration to disk, creating directories as needed.
func Save(cfg *Config) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

// configFilePath returns the absolute path to the configuration file.
func configFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configDirName, configFileName), nil
}
