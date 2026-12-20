package main

import (
	"net"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestBackendLifecycle(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(key, dir)
	}
	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"shape":"circle","slots":[{},{},{},{},{},{},{},{},{}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var loginEnabled bool
	b := Backend{setLogin: func(enabled bool) error {
		loginEnabled = enabled
		return nil
	}}
	if err := b.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer b.ServiceShutdown()
	c := b.Load()
	c.LaunchAtLogin = true
	slot := &c.Slots[4]
	slot.Enabled = false
	slot.Name = "One shot"
	slot.Kind = "TCP"
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	slot.Target = l.Addr().String()
	slot.IntervalMS = 10000
	slot.TimeoutMS = 4000
	slot.SlowAboveMS = 3000
	if err := b.Save(c); err != nil {
		t.Fatal(err)
	}
	if !loginEnabled {
		t.Fatal("launch preference was not applied")
	}
	if r, err := b.Test(*slot); err != nil || r.State != "healthy" {
		t.Fatal(r, err)
	}
	if b.Snapshot()[4].State != "disabled" {
		t.Fatal("test must not enable monitoring")
	}
	if err := b.Pause(true); err != nil {
		t.Fatal(err)
	}
	if !b.Paused() {
		t.Fatal("backend did not report pause")
	}
	status := b.Status()
	if !status.Paused || status.Config.Slots[4] != *slot || status.Results[4].State != "disabled" {
		t.Fatal(status)
	}
	if !regexp.MustCompile(`^[0-9]+[.][0-9]+[.][0-9]+$`).MatchString(b.Version()) {
		t.Fatal(b.Version())
	}
}
