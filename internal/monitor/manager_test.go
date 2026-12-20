package monitor

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Manager, Slot) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	m, err := Open(t.Context(), filepath.Join(t.TempDir(), "NetDots", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m, Slot{Enabled: true, Name: "Test", Kind: "TCP", Target: listener.Addr().String(), IntervalMS: 1000, TimeoutMS: 5000, SlowAboveMS: 4000}
}

func TestNineSlots(t *testing.T) {
	m, s := fixture(t)
	c := m.Load()
	for i, r := range m.Snapshot() {
		if r.State != "empty" || m.workers[i] != nil {
			t.Fatal("unexpected startup probe")
		}
		c.Slots[i] = s
	}
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	first := m.workers
	for i, w := range first {
		if w == nil {
			t.Fatalf("no worker at %d", i)
		}
	}
	c.Slots[0] = Slot{}
	c.Slots[1].Enabled = false
	c.Slots[2].IntervalMS = 500
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		select {
		case <-first[i].done:
		default:
			t.Fatal("old worker still running")
		}
	}
	if m.workers[0] != nil || m.workers[1] != nil || first[2] == m.workers[2] || first[3] != m.workers[3] {
		t.Fatal("unexpected worker replacement")
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		snap := m.Snapshot()
		if snap[0].State != "empty" || snap[1].State != "disabled" {
			t.Fatal(snap)
		}
		if snap[2].State == "healthy" && snap[8].State == "healthy" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(snap)
		}
		time.Sleep(time.Millisecond)
	}
	if err := m.Pause(true); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot()[8].State != "paused" || m.workers[8] != nil {
		t.Fatal("not paused")
	}
	if err := m.Pause(false); err != nil || m.workers[8] == nil {
		t.Fatal("not resumed")
	}
	m.Close()
	if m.Snapshot()[8].State != "stopped" || m.Save(c) == nil {
		t.Fatal("not stopped")
	}
}

func TestConfigRoundTrip(t *testing.T) {
	m, s := fixture(t)
	c := m.Load()
	c.Shape = "square"
	c.LaunchAtLogin = true
	c.Slots[4] = s
	c.Slots[4].Enabled = false
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	m.Close()
	next, err := Open(t.Context(), m.path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if !reflect.DeepEqual(c, next.Load()) {
		t.Fatal("round trip mismatch")
	}
	st, err := os.Stat(m.path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0 {
		t.Fatal("config file should be private")
	}
	c.Slots[4].IntervalMS = 0
	if next.Save(c) == nil || next.Load().Slots[4].IntervalMS != 1000 {
		t.Fatal("invalid save changed config")
	}
	c.Slots = append(c.Slots, s)
	if next.Save(c) == nil {
		t.Fatal("accepted ten slots")
	}
	if err = os.WriteFile(m.path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(t.Context(), m.path); err == nil {
		t.Fatal("ignored corrupt config")
	}
}

func TestConcurrentAccess(t *testing.T) {
	m, s := fixture(t)
	var wg sync.WaitGroup
	for n := range 8 {
		wg.Go(func() {
			c := m.Load()
			c.Slots[n] = s
			if err := m.Save(c); err != nil {
				t.Error(err)
			}
			c.Slots[n].Name = "not shared"
			if err := m.Pause(n%2 == 0); err != nil {
				t.Error(err)
			}
			m.Snapshot()
		})
	}
	wg.Wait()
	for _, slot := range m.Load().Slots {
		if slot.Name == "not shared" {
			t.Fatal("aliased input")
		}
	}
}

func TestCancelInFlight(t *testing.T) {
	m, s := fixture(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	s.Kind = "HTTPS"
	s.Target = "https://" + l.Addr().String()
	s.TimeoutMS = 30000
	c := m.Load()
	c.Slots[8] = s
	if err = m.Save(c); err != nil {
		t.Fatal(err)
	}
	l.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second))
	conn, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	start := time.Now()
	m.Close()
	if time.Since(start) > 2*time.Second {
		t.Fatal("shutdown did not cancel in-flight request")
	}
}

func TestInvalidTarget(t *testing.T) {
	for _, p := range [][2]string{{"TCP", ":22"}, {"TCP", "localhost:65536"}, {"HTTPS", "file:///tmp"}, {"HTTPS", "https://user:secret@localhost"}, {"HTTPS", "http://localhost"}, {"DNS", "localhost"}} {
		if _, err := Probe(context.Background(), p[0], p[1], time.Second); err == nil {
			t.Fatalf("accepted %v", p)
		}
	}
}
