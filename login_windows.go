package main

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

const loginValueName = "NetDots"

func setLaunchAtLogin(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err := key.DeleteValue(loginValueName)
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := executablePath()
	if err != nil {
		return err
	}
	return key.SetStringValue(loginValueName, `"`+exe+`"`)
}
