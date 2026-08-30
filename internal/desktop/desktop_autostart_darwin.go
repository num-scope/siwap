//go:build darwin

package desktop

import (
	"os"
	"path/filepath"
)

func enableLaunchAtLogin(target string) error {
	path, err := launchAgentFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := launchAgentPlist(autostartLabel, launchProgramArgs(target))
	return os.WriteFile(path, []byte(body), 0o644)
}

func disableLaunchAtLogin() error {
	path, err := launchAgentFile()
	if err != nil {
		return err
	}
	return removeFileIfExists(path)
}

func launchAgentFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", autostartLabel+".plist"), nil
}
