package main

import (
	"os"
	"path/filepath"
	"strings"
)

func setLaunchAtLogin(enabled bool) error {
	path, err := autostartPath()
	if err != nil {
		return err
	}
	if !enabled {
		err := os.Remove(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := executablePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	desktop := "[Desktop Entry]\nType=Application\nName=NetDots\nExec=" + desktopExec(exe) + "\nX-GNOME-Autostart-enabled=true\n"
	return os.WriteFile(path, []byte(desktop), 0644)
}

func autostartPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "netdots.desktop"), nil
}

func desktopExec(exe string) string {
	if strings.ContainsAny(exe, " \t\"'\\") {
		return `"` + strings.ReplaceAll(exe, `"`, `\"`) + `"`
	}
	return exe
}
