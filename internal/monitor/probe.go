package monitor

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Probe measures TCP connect or HTTPS response headers without following redirects.
func Probe(ctx context.Context, kind, target string, timeout time.Duration) (int64, error) {
	if err := validateTarget(kind, target); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	switch kind {
	case "TCP":
		conn, err := new(net.Dialer).DialContext(ctx, "tcp", target)
		if err != nil {
			return 0, err
		}
		conn.Close()
	case "HTTPS":
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return 0, err
		}
		res, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		res.Body.Close()
		if res.StatusCode >= 400 {
			return 0, errors.New(res.Status)
		}
	}
	return time.Since(start).Milliseconds(), nil
}

type Result struct {
	State     string `json:"state"`
	LatencyMS int64  `json:"latencyMs"`
	CheckedAt int64  `json:"checkedAt"`
	Error     string `json:"error,omitempty"`
}

func check(ctx context.Context, s Slot) Result {
	ms, err := Probe(ctx, s.Kind, s.Target, time.Duration(s.TimeoutMS)*time.Millisecond)
	r := Result{LatencyMS: ms, CheckedAt: time.Now().UnixMilli(), State: "healthy"}
	if err != nil {
		r.State = "offline"
		r.Error = err.Error()
	} else if ms > int64(s.SlowAboveMS) {
		r.State = "slow"
	}
	return r
}
