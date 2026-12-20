//go:build !darwin && !windows && !linux

package main

func setLaunchAtLogin(bool) error { return nil }
