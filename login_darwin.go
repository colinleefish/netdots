package main

/*
#cgo LDFLAGS: -framework Foundation -framework ServiceManagement
#include "login_darwin.h"
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
)

func setLaunchAtLogin(enabled bool) error {
	_ = removeLegacyLaunchAgent()
	switch C.netdots_set_launch_at_login(boolToInt(enabled)) {
	case 0:
		return nil
	case 2:
		return fmt.Errorf("launch at login requires macOS 13 or later")
	default:
		return fmt.Errorf("could not update launch at login")
	}
}

func boolToInt(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

func removeLegacyLaunchAgent() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, "Library", "LaunchAgents", "com.colinleefish.netdots.plist")
	err = os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
