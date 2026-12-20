package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLaunchAtLogin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	if runtime.GOOS == "darwin" {
		if err := setLaunchAtLogin(false); err != nil {
			t.Fatal(err)
		}
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		legacy := filepath.Join(home, "Library", "LaunchAgents", "com.colinleefish.netdots.plist")
		if _, err := os.Stat(legacy); !os.IsNotExist(err) {
			t.Fatal("legacy launch agent still present")
		}
		return
	}
	if err := setLaunchAtLogin(true); err != nil {
		t.Fatal(err)
	}
	if path := loginItemPath(t); path != "" {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := setLaunchAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if path := loginItemPath(t); path != "" {
		if _, err := os.Stat(loginItemPath(t)); !os.IsNotExist(err) {
			t.Fatal("login item still present")
		}
	}
}

func loginItemPath(t *testing.T) string {
	t.Helper()
	switch runtime.GOOS {
	case "linux":
		dir, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(dir, "autostart", "netdots.desktop")
	default:
		return ""
	}
}
