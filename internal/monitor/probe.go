package monitor

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"
)

var client = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Probe measures TCP connect, a full HTTP(S) GET without redirects, or ICMP echo latency.
func Probe(ctx context.Context, kind Kind, target string, timeout time.Duration) (int64, error) {
	if err := validateTarget(kind, target); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	switch kind {
	case KindTCP:
		conn, err := new(net.Dialer).DialContext(ctx, "tcp", target)
		if err != nil {
			return 0, err
		}
		conn.Close()
	case KindHTTP:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return 0, err
		}
		res, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		_, copyErr := io.Copy(io.Discard, res.Body)
		closeErr := res.Body.Close()
		if res.StatusCode >= 400 {
			return 0, errors.New(res.Status)
		}
		if copyErr != nil {
			return 0, copyErr
		}
		if closeErr != nil {
			return 0, closeErr
		}
	case KindPING:
		if err := pingHost(ctx, target); err != nil {
			return 0, err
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
		r.Error = failReason(err)
	} else if ms > int64(s.SlowAboveMS) {
		r.State = "slow"
	}
	return r
}

func failReason(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return "timeout"
	}
	if errors.Is(err, syscall.ECONNRESET) {
		return "reset"
	}
	msg := err.Error()
	if strings.Contains(msg, "connection reset") || strings.Contains(msg, "forcibly closed") {
		return "reset"
	}
	return msg
}
