package main

import (
	"context"
	_ "embed"
	"log"
	"os"
	"path/filepath"

	"github.com/colinleefish/netdots/internal/monitor"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed privacy/privacy.html
var privacyHTML []byte

const supportURL = "https://github.com/colinleefish/netdots/issues"

const version = "0.1.3"

// Backend owns the schedule independently of webview timers and visibility.
type Backend struct {
	manager *monitor.Manager
}

func (b *Backend) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	b.manager, err = monitor.Open(ctx, path)
	if err != nil {
		return err
	}
	if err := setLaunchAtLogin(b.manager.Load().LaunchAtLogin); err != nil {
		log.Printf("launch at login: %v", err)
	}
	return nil
}

func (b *Backend) ServiceShutdown() error {
	if b.manager != nil {
		b.manager.Close()
	}
	return nil
}

func (b *Backend) Load() monitor.Config { return b.manager.Load() }
func (b *Backend) Save(c monitor.Config) error {
	if err := b.manager.Save(c); err != nil {
		return err
	}
	return setLaunchAtLogin(c.LaunchAtLogin)
}
func (b *Backend) Test(s monitor.Slot) (monitor.Result, error) { return b.manager.Test(s) }
func (b *Backend) Snapshot() []monitor.Result                  { return b.manager.Snapshot() }
func (b *Backend) Pause(paused bool) error                     { return b.manager.Pause(paused) }
func (b *Backend) Paused() bool                                { return b.manager.Paused() }
func (b *Backend) Version() string                             { return version }

func (b *Backend) OpenPrivacy() error {
	dir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "NetDots"), 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "NetDots", "privacy.html")
	if err := os.WriteFile(path, privacyHTML, 0644); err != nil {
		return err
	}
	return application.Get().Browser.OpenFile(path)
}

func (b *Backend) OpenSupport() error {
	return application.Get().Browser.OpenURL(supportURL)
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "NetDots", "config.json"), nil
}
