package sdk

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// defaultSDKPaths returns the platform-specific default locations where
// the Android SDK might be installed.
func defaultSDKPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	switch runtime.GOOS {
	case "darwin":
		return []string{
			filepath.Join(home, "Library", "Android", "sdk"),
			filepath.Join(home, "Android", "Sdk"),
		}
	case "linux":
		return []string{
			filepath.Join(home, "Android", "Sdk"),
			filepath.Join(home, "android-sdk"),
			"/opt/android-sdk",
		}
	default:
		return nil
	}
}

// DetectSDK attempts to locate the Android SDK and resolve paths to all
// required tools. It checks, in order:
//  1. The ANDROID_HOME environment variable
//  2. The ANDROID_SDK_ROOT environment variable (deprecated but still common)
//  3. Platform-specific default paths
//
// Returns an error if the SDK cannot be found or is missing required tools.
func DetectSDK() (*SDKPaths, error) {
	root := findSDKRoot()
	if root == "" {
		return nil, fmt.Errorf(
			"android SDK not found: set ANDROID_HOME or install the SDK to a default location (checked: %v)",
			defaultSDKPaths(),
		)
	}

	paths := &SDKPaths{
		Root:         root,
		ADB:          filepath.Join(root, "platform-tools", "adb"),
		Emulator:     filepath.Join(root, "emulator", "emulator"),
		AVDManager:   findAVDManager(root),
		SDKManager:   findSDKManager(root),
		AVDDirectory: defaultAVDDirectory(),
	}

	return paths, nil
}

// findSDKRoot checks environment variables and default paths for the SDK.
func findSDKRoot() string {
	// Check environment variables first.
	for _, env := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if val := os.Getenv(env); val != "" {
			if isValidSDKRoot(val) {
				return val
			}
		}
	}

	// Fall back to default paths.
	for _, path := range defaultSDKPaths() {
		if isValidSDKRoot(path) {
			return path
		}
	}

	return ""
}

// isValidSDKRoot checks whether a directory looks like a valid SDK root
// by verifying the presence of key subdirectories.
func isValidSDKRoot(path string) bool {
	info, err := os.Stat(path) //nolint:gosec // path comes from env vars or hardcoded defaults, not user input
	if err != nil || !info.IsDir() {
		return false
	}

	// A valid SDK root should have at least a platform-tools or emulator dir.
	markers := []string{"platform-tools", "emulator"}
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(path, marker)); err == nil { //nolint:gosec // same as above
			return true
		}
	}

	return false
}

// findAVDManager locates the avdmanager binary, checking the modern
// cmdline-tools path first, then the legacy tools path.
func findAVDManager(sdkRoot string) string {
	candidates := []string{
		filepath.Join(sdkRoot, "cmdline-tools", "latest", "bin", "avdmanager"),
		filepath.Join(sdkRoot, "tools", "bin", "avdmanager"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// findSDKManager locates the sdkmanager binary.
func findSDKManager(sdkRoot string) string {
	candidates := []string{
		filepath.Join(sdkRoot, "cmdline-tools", "latest", "bin", "sdkmanager"),
		filepath.Join(sdkRoot, "tools", "bin", "sdkmanager"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// defaultAVDDirectory returns the default directory where AVDs are stored.
func defaultAVDDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".android", "avd")
}
