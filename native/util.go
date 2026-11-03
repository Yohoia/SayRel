package native

import (
	"sync"
	"time"
)

var utilOnce sync.Once
var utilErr error

var (
	utilFreeString             func(*byte)
	utilCheckAccessibility     func(prompt int32) int32
	utilDeviceIsLidOpen        func() int32
	utilDeviceIsLidOpenAsync   func(id int32, cb uintptr)
	utilGetDeviceID            func() *byte
	utilGetAudioDevicesJSON    func() *byte
	utilGetAudioDevicesAsync   func(id int32, cb uintptr)
	utilIsAudioMuted           func() int32
	utilMuteAudio              func() int32
	utilUnmuteAudio            func() int32
	utilLaunchApplication      func(name string) int32
)

var utilHub = newStringRequestHub()

func loadUtil() error {
	utilOnce.Do(func() {
		l, err := load("UtilHelper")
		if err != nil {
			utilErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"freeString", &utilFreeString},
			{"checkAccessibilityPermission", &utilCheckAccessibility},
			{"deviceIsLidOpen", &utilDeviceIsLidOpen},
			{"deviceIsLidOpenAsync", &utilDeviceIsLidOpenAsync},
			{"getDeviceId", &utilGetDeviceID},
			{"getAudioDevicesJSON", &utilGetAudioDevicesJSON},
			{"getAudioDevicesJSONAsync", &utilGetAudioDevicesAsync},
			{"isAudioMuted", &utilIsAudioMuted},
			{"muteAudio", &utilMuteAudio},
			{"unmuteAudio", &utilUnmuteAudio},
			{"launchApplicationByName", &utilLaunchApplication},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				utilErr = err
				return
			}
		}
		freeString = utilFreeString
	})
	return utilErr
}

// AccessibilityPermission reports whether the process is trusted for
// Accessibility. When prompt is true macOS may show the permission dialog.
func AccessibilityPermission(prompt bool) bool {
	if err := loadUtil(); err != nil {
		return false
	}
	return utilCheckAccessibility(boolInt32(prompt)) != 0
}

// DeviceIsLidOpen reports whether the laptop lid is open (defaults true on
// desktops where the clamshell property is absent).
func DeviceIsLidOpen() bool {
	if err := loadUtil(); err != nil {
		return true
	}
	return utilDeviceIsLidOpen() != 0
}

// DeviceIsLidOpenAsync is the async variant.
func DeviceIsLidOpenAsync(timeout time.Duration) (string, error) {
	if err := loadUtil(); err != nil {
		return "", err
	}
	return utilHub.call(utilDeviceIsLidOpenAsync, timeout)
}

// DeviceID returns a stable, non-identifying device id derived from the
// platform UUID.
func DeviceID() (string, error) {
	if err := loadUtil(); err != nil {
		return "", err
	}
	return copyCString(utilGetDeviceID()), nil
}

// AudioDevicesJSON returns every CoreAudio input device as JSON.
func AudioDevicesJSON() (string, error) {
	if err := loadUtil(); err != nil {
		return "", err
	}
	return copyCString(utilGetAudioDevicesJSON()), nil
}

// AudioDevicesAsync is the async variant.
func AudioDevicesAsync(timeout time.Duration) (string, error) {
	if err := loadUtil(); err != nil {
		return "", err
	}
	return utilHub.call(utilGetAudioDevicesAsync, timeout)
}

// IsAudioMuted reports whether the default output is muted.
func IsAudioMuted() bool {
	if err := loadUtil(); err != nil {
		return false
	}
	return utilIsAudioMuted() != 0
}

// MuteAudio mutes the default output device.
func MuteAudio() int32 {
	if err := loadUtil(); err != nil {
		return -1
	}
	return utilMuteAudio()
}

// UnmuteAudio unmutes the default output device.
func UnmuteAudio() int32 {
	if err := loadUtil(); err != nil {
		return -1
	}
	return utilUnmuteAudio()
}

// LaunchApplicationByName opens an app by display name or bundle id.
func LaunchApplicationByName(name string) int32 {
	if err := loadUtil(); err != nil {
		return -1
	}
	return utilLaunchApplication(name)
}
