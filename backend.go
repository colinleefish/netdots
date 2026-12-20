package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/colinleefish/netdots/internal/monitor"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Backend owns the schedule independently of webview timers and visibility.
type Backend struct {
	manager *monitor.Manager
}

func (b *Backend) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	b.manager, err = monitor.Open(ctx, filepath.Join(dir, "NetDots", "config.json"))
	return err
}

func (b *Backend) ServiceShutdown() error {
	if b.manager != nil {
		b.manager.Close()
	}
	return nil
}

func (b *Backend) Load() monitor.Config                        { return b.manager.Load() }
func (b *Backend) Save(c monitor.Config) error                 { return b.manager.Save(c) }
func (b *Backend) Test(s monitor.Slot) (monitor.Result, error) { return b.manager.Test(s) }
func (b *Backend) Snapshot() []monitor.Result                  { return b.manager.Snapshot() }
func (b *Backend) Pause(paused bool) error                     { return b.manager.Pause(paused) }
