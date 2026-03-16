// Package sdk provides abstractions over Android SDK command-line tools.
//
// This package wraps adb, emulator, avdmanager, and sdkmanager to provide
// typed Go interfaces for managing Android Virtual Devices and connected
// hardware devices. All interactions with the Android SDK go through this
// package, keeping the TUI layer decoupled from CLI parsing logic.
package sdk

// DeviceState represents the connection state of an ADB device.
type DeviceState string

const (
	// StateOnline indicates the device is connected and responsive.
	StateOnline DeviceState = "device"

	// StateOffline indicates the device is connected but not responsive.
	StateOffline DeviceState = "offline"

	// StateUnauthorized indicates the device has not accepted the ADB key.
	StateUnauthorized DeviceState = "unauthorized"

	// StateNoDevice indicates no device is connected at this serial.
	StateNoDevice DeviceState = "no device"
)

// DeviceType classifies how a device is connected.
type DeviceType string

const (
	// DeviceTypeUSB is a physically connected device.
	DeviceTypeUSB DeviceType = "usb"

	// DeviceTypeWireless is a device connected via TCP/IP (adb connect).
	DeviceTypeWireless DeviceType = "wireless"

	// DeviceTypeEmulator is a running Android emulator instance.
	DeviceTypeEmulator DeviceType = "emulator"
)

// Device represents a connected ADB device (physical, wireless, or emulator).
type Device struct {
	Serial    string      // e.g., "emulator-5554", "192.168.1.42:5555", "R5CR1234567"
	Model     string      // Device model name
	Product   string      // Product name
	State     DeviceState // Current connection state
	Type      DeviceType  // How the device is connected
	Transport string      // Transport ID
}

// AVDStatus represents whether an AVD is currently running.
type AVDStatus string

const (
	// AVDStopped means the AVD is not running.
	AVDStopped AVDStatus = "stopped"

	// AVDRunning means the AVD is currently running in an emulator.
	AVDRunning AVDStatus = "running"
)

// AVD represents an Android Virtual Device configuration.
type AVD struct {
	Name   string    // AVD name (directory name under ~/.android/avd/)
	Device string    // Device profile (e.g., "pixel_7")
	Path   string    // Absolute path to the AVD directory
	Target string    // Target platform (e.g., "Google APIs")
	API    int       // API level (e.g., 34)
	ABI    string    // ABI (e.g., "x86_64", "arm64-v8a")
	Status AVDStatus // Whether the AVD is currently running
	Serial string    // Emulator serial if running (e.g., "emulator-5554")
}

// EmulatorOptions configures how an emulator instance is launched.
type EmulatorOptions struct {
	AVDName    string // Name of the AVD to launch
	Headless   bool   // Run without a window (-no-window)
	NoAudio    bool   // Disable audio (-no-audio)
	NoBootAnim bool   // Skip boot animation (-no-boot-anim)
	GPU        string // GPU mode: "auto", "host", "swiftshader_indirect", "off"
	WipeData   bool   // Wipe user data on start (-wipe-data)
	ColdBoot   bool   // Force cold boot (-no-snapshot-load)
	Port       int    // Console port (0 = auto-assign)
}

// SDKPaths holds resolved paths to Android SDK tools.
type SDKPaths struct {
	Root         string // SDK root directory (ANDROID_HOME)
	ADB          string // Path to adb binary
	Emulator     string // Path to emulator binary
	AVDManager   string // Path to avdmanager binary
	SDKManager   string // Path to sdkmanager binary
	AVDDirectory string // Path to AVD storage (~/.android/avd/)
}
