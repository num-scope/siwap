//go:build !darwin && !linux && !windows

package desktop

func enableLaunchAtLogin(string) error { return nil }

func disableLaunchAtLogin() error { return nil }
