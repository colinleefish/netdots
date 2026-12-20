package autostart

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

const loginValueName = "NetDots"

func SetEnabled(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return setLoginValue(key, enabled)
}

func setLoginValue(key registry.Key, enabled bool) error {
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
