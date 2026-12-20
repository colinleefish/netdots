package monitor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
	"time"
)

func TestFailReason(t *testing.T) {
	if failReason(context.DeadlineExceeded) != "timeout" {
		t.Fatal("deadline")
	}
	if failReason(fmt.Errorf("read: %w", syscall.ECONNRESET)) != "reset" {
		t.Fatal("econnreset")
	}
	reset := errors.New(`Get "https://example.com": read tcp 127.0.0.1:50043->127.0.0.1:443: read: connection reset by peer`)
	if failReason(reset) != "reset" {
		t.Fatal(failReason(reset))
	}
	other := errors.New("no such host")
	if failReason(other) != "no such host" {
		t.Fatal(failReason(other))
	}
}

func TestInvalidTarget(t *testing.T) {
	for _, p := range []struct {
		kind   Kind
		target string
	}{
		{"TCP", ":22"},
		{"TCP", "localhost:65536"},
		{"HTTP", "file:///tmp"},
		{"HTTP", "https://user:secret@localhost"},
		{"HTTP", "ftp://localhost"},
		{"HTTP", "localhost"},
		{"DNS", "localhost"},
		{"PING", "https://example.com"},
		{"PING", "localhost:443"},
		{"PING", ""},
	} {
		if _, err := Probe(context.Background(), p.kind, p.target, time.Second); err == nil {
			t.Fatalf("accepted %v", p)
		}
	}
}

func TestTCPProbe(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err = Probe(t.Context(), "TCP", l.Addr().String(), time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPProbe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method %s", r.Method)
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/error", http.StatusFound)
		case "/error":
			w.WriteHeader(http.StatusBadRequest)
		case "/short":
			w.Header().Set("Content-Length", "20")
			fmt.Fprint(w, "short")
		default:
			fmt.Fprint(w, "ok")
		}
	}))
	defer server.Close()
	for path, wantError := range map[string]bool{"/": false, "/redirect": false, "/error": true, "/short": true} {
		_, err := Probe(t.Context(), "HTTP", server.URL+path, 3*time.Second)
		if (err != nil) != wantError {
			t.Errorf("%s: got %v, want error %v", path, err, wantError)
		}
	}
}

func TestHTTPCheckType(t *testing.T) {
	for _, target := range []string{"http://example.com", "https://example.com"} {
		if err := validateTarget("HTTP", target); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if err := validateTarget("HTTPS", "https://example.com"); err == nil {
		t.Fatal("HTTPS is a URL scheme, not a check type")
	}
}

func TestPingCheckType(t *testing.T) {
	if err := validateTarget("PING", "localhost"); err != nil {
		t.Fatal(err)
	}
	if err := validateTarget("Ping", "localhost"); err == nil {
		t.Fatal("accepted mixed-case check type")
	}
}
