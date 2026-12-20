package monitor

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const Size = 9

type Config struct {
	Slots         []Slot `json:"slots"`
	Shape         string `json:"shape"`
	LaunchAtLogin bool   `json:"launchAtLogin"`
}

type Slot struct {
	Enabled     bool   `json:"enabled"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Target      string `json:"target"`
	IntervalMS  int    `json:"intervalMs"`
	TimeoutMS   int    `json:"timeoutMs"`
	SlowAboveMS int    `json:"slowAboveMs"`
}

func (s Slot) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("missing name")
	}
	if s.IntervalMS < 100 || s.IntervalMS > 86400000 {
		return errors.New("interval must be 100–86400000 ms")
	}
	if s.TimeoutMS < 1 || s.TimeoutMS > 300000 {
		return errors.New("timeout must be 1–300000 ms")
	}
	if s.SlowAboveMS < 1 || s.SlowAboveMS > s.TimeoutMS {
		return errors.New("slow threshold must be positive and at most the timeout")
	}
	return validateTarget(s.Kind, s.Target)
}

func validateTarget(kind, target string) error {
	var port string
	switch kind {
	case "TCP":
		host, p, err := net.SplitHostPort(target)
		if err != nil || host == "" || strings.ContainsAny(host, " /\t\r\n") {
			return errors.New("expected host:port")
		}
		port = p
	case "HTTPS":
		u, err := url.Parse(target)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.HasSuffix(u.Host, ":") {
			return errors.New("expected https:// URL without credentials")
		}
		port = u.Port()
		if port == "" {
			return nil
		}
	default:
		return errors.New("unsupported check")
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return errors.New("invalid port")
	}
	return nil
}

func (c Config) validate() error {
	if len(c.Slots) != Size {
		return errors.New("expected nine slots")
	}
	if c.Shape != "circle" && c.Shape != "square" {
		return errors.New("invalid shape")
	}
	for i, s := range c.Slots {
		if s == (Slot{}) {
			continue
		}
		if err := s.Validate(); err != nil {
			return fmt.Errorf("slot %d: %w", i+1, err)
		}
	}
	return nil
}

func readConfig(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{Shape: "circle", Slots: make([]Slot, Size)}, nil
	}
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	return c, c.validate()
}

func writeConfig(path string, c Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".netdots-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(c); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
