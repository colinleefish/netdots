package main

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"
)

const timeout = 4 * time.Second

// Check performs a single user-configured check. Never invoke a shell.
func (c *Controller) Check(kind, target string) (int64, error) {
	start := time.Now()
	switch kind {
	case "TCP":
		conn, err := net.DialTimeout("tcp", target, timeout)
		if err != nil {
			return 0, err
		}
		conn.Close()
	case "HTTPS":
		u, err := url.Parse(target)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return 0, errors.New("expected https:// URL")
		}
		client := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := client.Get(target)
		if err != nil {
			return 0, err
		}
		res.Body.Close()
		if res.StatusCode >= 400 {
			return 0, errors.New(res.Status)
		}
	default:
		return 0, errors.New("unsupported check")
	}
	return time.Since(start).Milliseconds(), nil
}
