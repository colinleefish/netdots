package monitor

import (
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
	path := filepath.Join(t.TempDir(), "NetDots", "config.json")
	if err := writeConfig(path, Config{Shape: "circle", Slots: make([]Slot, Size)}); err != nil {
		t.Fatal(err)
	}
	m, err := Open(t.Context(), path)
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
	var healthy Result
	deadline := time.Now().Add(3 * time.Second)
	for {
		snap := m.Snapshot()
		if snap[0].State != "empty" || snap[1].State != "disabled" {
			t.Fatal(snap)
		}
		if snap[2].State == "healthy" && snap[8].State == "healthy" {
			healthy = snap[8]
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
	if !m.Paused() {
		t.Fatal("paused flag missing")
	}
	paused := m.Snapshot()[8]
	if paused.State != "paused" || paused.LatencyMS != healthy.LatencyMS || paused.CheckedAt != healthy.CheckedAt || m.workers[8] != nil {
		t.Fatal("not paused", paused)
	}
	if err := m.Pause(false); err != nil || m.workers[8] == nil || m.Paused() {
		t.Fatal("not resumed")
	}
	m.Close()
	if m.Snapshot()[8].State != "stopped" || m.Save(c) == nil {
		t.Fatal("not stopped")
	}
}

func TestFirstInstallSeedsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "NetDots", "config.json")
	// Read defaults without starting probes against public hosts.
	first, err := readConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, defaultConfig()) {
		t.Fatal(first)
	}
	defaults := NewSlot()
	for i, slot := range first.Slots {
		if !slot.Enabled || slot.IntervalMS != defaults.IntervalMS || slot.TimeoutMS != defaults.TimeoutMS || slot.SlowAboveMS != defaults.SlowAboveMS {
			t.Fatalf("unexpected preset defaults for slot %d: %+v", i+1, slot)
		}
	}
	again, err := readConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again, first) {
		t.Fatal("reopen changed the first install")
	}
	clear(again.Slots)
	if err := writeConfig(path, again); err != nil {
		t.Fatal(err)
	}

	kept, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer kept.Close()
	for i, s := range kept.Load().Slots {
		if s != (Slot{}) || kept.workers[i] != nil {
			t.Fatalf("cleared slot %d was refilled", i+1)
		}
	}
}

func TestPausedWithoutActiveSlots(t *testing.T) {
	m, _ := fixture(t)
	if err := m.Pause(true); err != nil {
		t.Fatal(err)
	}
	if !m.Paused() {
		t.Fatal("pause with empty slots was not recorded")
	}
	for _, r := range m.Snapshot() {
		if r.State != "empty" {
			t.Fatal(r)
		}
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
	s.Kind = "HTTP"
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

func TestHTTPTargetAccepted(t *testing.T) {
	m, s := fixture(t)
	s.Enabled = false
	s.Kind = "HTTP"
	s.Target = "http://example.com"
	c := m.Load()
	c.Slots[8] = s
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	saved, err := readConfig(m.path)
	if err != nil || saved.Slots[8] != s {
		t.Fatalf("HTTP config round trip: %v, %v", saved, err)
	}
}

func TestPausedTargetChangeDropsOldReading(t *testing.T) {
	m, slot := fixture(t)
	c := m.Load()
	c.Slots[0] = slot
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for m.Snapshot()[0].CheckedAt == 0 {
		if time.Now().After(deadline) {
			t.Fatal("missing initial reading")
		}
		time.Sleep(time.Millisecond)
	}
	if err := m.Pause(true); err != nil {
		t.Fatal(err)
	}
	c.Slots[0].Target = "localhost:443"
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	if got := m.Snapshot()[0]; got != (Result{State: "paused"}) {
		t.Fatalf("new target inherited old reading: %+v", got)
	}
}

func TestStatusChangesWithoutWebview(t *testing.T) {
	m, slot := fixture(t)
	var sequence uint64
	next := func() Status {
		t.Helper()
		select {
		case <-m.Changes():
			status := m.Status()
			if status.Sequence <= sequence {
				t.Fatal("snapshot sequence did not advance")
			}
			sequence = status.Sequence
			return status
		case <-time.After(3 * time.Second):
			t.Fatal("missing change notification")
			return Status{}
		}
	}
	c := next().Config
	slot.IntervalMS = 100
	c.Slots[8] = slot
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	first := next()
	if first.Results[8].State == "pending" {
		first = next()
	}
	if first.Results[8].State != "healthy" {
		t.Fatal(first)
	}
	for next().Results[8].CheckedAt == first.Results[8].CheckedAt {
	}
	if err := m.Pause(true); err != nil {
		t.Fatal(err)
	}
	if status := next(); !status.Paused || status.Results[8].State != "paused" {
		t.Fatal(status)
	}
	c.Shape = "square"
	if err := m.Save(c); err != nil {
		t.Fatal(err)
	}
	if next().Config.Shape != "square" {
		t.Fatal("shape change lost while paused")
	}
}
