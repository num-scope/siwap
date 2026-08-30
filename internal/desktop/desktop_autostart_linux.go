//go:build linux

package desktop

import (
	"os"
	"path/filepath"
)

func enableLaunchAtLogin(target string) error {
	path, err := linuxAutostartFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(linuxDesktopEntry("Siwap", target)), 0o644)
}

func disableLaunchAtLogin() error {
	path, err := linuxAutostartFile()
	if err != nil {
		return err
	}
	return removeFileIfExists(path)
}

func linuxAutostartFile() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config")
	}
	return filepath.Join(configDir, "autostart", "siwap.desktop"), nil
}
