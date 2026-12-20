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

type Kind string

const (
	KindPING Kind = "PING"
	KindTCP  Kind = "TCP"
	KindHTTP Kind = "HTTP"
)

type Slot struct {
	Enabled     bool   `json:"enabled"`
	Name        string `json:"name"`
	Kind        Kind   `json:"kind"`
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

func validateTarget(kind Kind, target string) error {
	var port string
	switch kind {
	case KindTCP:
		host, p, err := net.SplitHostPort(target)
		if err != nil || host == "" || strings.ContainsAny(host, " /\t\r\n") {
			return errors.New("expected host:port")
		}
		port = p
	case KindHTTP:
		u, err := url.Parse(target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.HasSuffix(u.Host, ":") {
			return errors.New("expected http or https URL without credentials")
		}
		port = u.Port()
		if port == "" {
			return nil
		}
	case KindPING:
		return validatePingTarget(target)
	default:
		return errors.New("unsupported check")
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return errors.New("invalid port")
	}
	return nil
}

func validatePingTarget(target string) error {
	host := strings.TrimSpace(target)
	if host == "" || host != target || strings.ContainsAny(host, " \t\r\n/") || strings.Contains(host, "://") {
		return errors.New("expected hostname or IP")
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if ip := net.ParseIP(host); ip != nil {
		return nil
	}
	if _, _, err := net.SplitHostPort(target); err == nil {
		return errors.New("expected hostname or IP")
	}
	if strings.Contains(host, ":") {
		return errors.New("expected hostname or IP")
	}
	if len(host) > 253 {
		return errors.New("expected hostname or IP")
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

// NewSlot supplies the same timing defaults to the editor and first launch.
func NewSlot() Slot {
	return Slot{Enabled: true, Kind: KindTCP, IntervalMS: 10000, TimeoutMS: 2000, SlowAboveMS: 200}
}

func defaultConfig() Config {
	slot := func(name string, kind Kind, target string) Slot {
		s := NewSlot()
		s.Name, s.Kind, s.Target = name, kind, target
		return s
	}
	return Config{
		Shape: "circle",
		Slots: []Slot{
			slot("AliDNS", KindPING, "223.5.5.5"),
			slot("DNSPod", KindPING, "119.29.29.29"),
			slot("Google DNS", KindPING, "8.8.8.8"),
			slot("Baidu", KindTCP, "www.baidu.com:443"),
			slot("Apple", KindTCP, "www.apple.com:443"),
			slot("GitHub", KindTCP, "github.com:443"),
			slot("Baidu Web", KindHTTP, "https://www.baidu.com"),
			slot("Apple Web", KindHTTP, "https://www.apple.com"),
			slot("GitHub Web", KindHTTP, "https://github.com"),
		},
	}
}

func readConfig(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		c = defaultConfig()
		if err = writeConfig(path, c); err != nil {
			return Config{}, err
		}
		return c, nil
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
