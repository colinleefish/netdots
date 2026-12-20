//go:build !darwin && !windows && !linux

package autostart

func SetEnabled(bool) error { return nil }
