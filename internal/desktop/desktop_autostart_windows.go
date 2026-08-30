//go:build windows

package desktop

import "golang.org/x/sys/windows/registry"

const windowsRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const windowsRunName = "Siwap"

func enableLaunchAtLogin(target string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, windowsRunKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(windowsRunName, windowsRunValue(target))
}

func disableLaunchAtLogin() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, windowsRunKey, registry.SET_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	defer key.Close()
	err = key.DeleteValue(windowsRunName)
	if err == nil || err == registry.ErrNotExist {
		return nil
	}
	return err
}
