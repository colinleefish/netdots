package autostart

/*
#cgo LDFLAGS: -framework Foundation -framework ServiceManagement
#include "login_darwin.h"
*/
import "C"

import "fmt"

func SetEnabled(enabled bool) error {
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
