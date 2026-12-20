package autostart

import (
	"crypto/rand"
	"errors"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestLaunchAtLogin(t *testing.T) {
	// Never touch the user's Run key in tests.
	path := `Software\NetDotsTest-` + rand.Text()
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer registry.DeleteKey(registry.CURRENT_USER, path)
	defer key.Close()
	if err := setLoginValue(key, true); err != nil {
		t.Fatal(err)
	}
	if value, _, err := key.GetStringValue(loginValueName); err != nil || value == "" {
		t.Fatal(value, err)
	}
	if err := setLoginValue(key, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := key.GetStringValue(loginValueName); !errors.Is(err, registry.ErrNotExist) {
		t.Fatal("login item still present", err)
	}
}
