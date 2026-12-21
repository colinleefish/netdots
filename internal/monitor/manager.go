package monitor

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type Manager struct {
	mu       sync.Mutex
	applyMu  sync.Mutex
	ctx      context.Context
	cancel   context.CancelFunc
	path     string
	config   Config
	paused   bool
	workers  [Size]*worker
	last     [Size]Result
	changes  chan struct{}
	sequence uint64
}

type worker struct {
	cancel context.CancelFunc
	done   chan struct{}
	latest atomic.Pointer[Result]
}

func Open(parent context.Context, path string) (*Manager, error) {
	c, err := readConfig(path)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	m := &Manager{ctx: ctx, cancel: cancel, path: path, changes: make(chan struct{}, 1)}
	m.apply(c)
	return m, nil
}

// Changes coalesces notifications for a single consumer. Read Status after
// receiving a signal so slow UI updates never block network checks.
func (m *Manager) Changes() <-chan struct{} { return m.changes }

func (m *Manager) notify() {
	select {
	case m.changes <- struct{}{}:
	default:
	}
}

func (m *Manager) Load() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.configLocked()
}

func (m *Manager) configLocked() Config {
	c := m.config
	c.Slots = slices.Clone(c.Slots)
	return c
}

func (m *Manager) Save(c Config) error {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	m.mu.Lock()
	if err := m.ctx.Err(); err != nil {
		m.mu.Unlock()
		return err
	}
	c.Slots = slices.Clone(c.Slots)
	if err := c.validate(); err != nil {
		m.mu.Unlock()
		return err
	}
	if err := writeConfig(m.path, c); err != nil {
		m.mu.Unlock()
		return err
	}
	m.mu.Unlock()
	m.apply(c)
	return nil
}

func (m *Manager) Test(s Slot) (Result, error) {
	if err := s.Validate(); err != nil {
		return Result{}, err
	}
	if err := m.ctx.Err(); err != nil {
		return Result{}, err
	}
	return check(m.ctx, s), nil
}

func (m *Manager) Pause(paused bool) error {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	m.mu.Lock()
	if err := m.ctx.Err(); err != nil {
		m.mu.Unlock()
		return err
	}
	m.paused = paused
	c := m.configLocked()
	m.mu.Unlock()
	m.apply(c)
	return nil
}

func (m *Manager) Paused() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.paused
}

func (m *Manager) Close() {
	m.applyMu.Lock()
	defer m.applyMu.Unlock()
	m.cancel()
	m.apply(m.Load())
}

// apply serializes worker replacement. Snapshot and Load only take mu, so they
// stay available while cancelled workers finish.
func (m *Manager) apply(c Config) {
	m.mu.Lock()
	stopping := m.stopStale(c)
	m.mu.Unlock()
	for _, w := range stopping {
		<-w.done
	}
	m.mu.Lock()
	m.startNeeded()
	m.notify()
	m.mu.Unlock()
}

func (m *Manager) stopStale(c Config) []*worker {
	var stopping []*worker
	for i, s := range c.Slots {
		enabled := s.Enabled && !m.paused && m.ctx.Err() == nil
		// A reading belongs to the check, even when its worker is paused.
		sameTarget := i < len(m.config.Slots) && m.config.Slots[i].Kind == s.Kind && m.config.Slots[i].Target == s.Target
		if !sameTarget {
			m.last[i] = Result{}
		}
		old := m.workers[i]
		if old == nil {
			continue
		}
		if enabled && m.config.Slots[i] == s {
			continue
		}
		if r := old.latest.Load(); sameTarget && r != nil {
			m.last[i] = *r
		}
		old.cancel()
		m.workers[i] = nil
		stopping = append(stopping, old)
	}
	m.config = c
	m.config.Slots = slices.Clone(c.Slots)
	return stopping
}

func (m *Manager) startNeeded() {
	for i, s := range m.config.Slots {
		enabled := s.Enabled && !m.paused && m.ctx.Err() == nil
		if !enabled || m.workers[i] != nil {
			continue
		}
		ctx, cancel := context.WithCancel(m.ctx)
		w := &worker{cancel: cancel, done: make(chan struct{})}
		m.workers[i] = w
		go w.run(ctx, s, m.notify)
	}
}

func (w *worker) run(ctx context.Context, s Slot, notify func()) {
	defer close(w.done)
	ticker := time.NewTicker(time.Duration(s.IntervalMS) * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		r := check(ctx, s)
		w.latest.Store(&r)
		notify()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Manager) Snapshot() []Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

type Status struct {
	Sequence uint64   `json:"sequence"`
	Config   Config   `json:"config"`
	Results  []Result `json:"results"`
	Paused   bool     `json:"paused"`
}

// Status keeps each reading paired with the configuration that produced it.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Order push events and direct reads even when the bridge delivers them out of order.
	m.sequence++
	return Status{Sequence: m.sequence, Config: m.configLocked(), Results: m.snapshotLocked(), Paused: m.paused}
}

func (m *Manager) snapshotLocked() []Result {
	out := make([]Result, Size)
	for i, s := range m.config.Slots {
		switch {
		case s == (Slot{}):
			out[i].State = "empty"
		case !s.Enabled:
			out[i].State = "disabled"
		case m.paused:
			out[i] = m.last[i]
			out[i].State = "paused"
		case m.workers[i] == nil:
			out[i].State = "stopped"
		default:
			if r := m.workers[i].latest.Load(); r != nil {
				out[i] = *r
			} else if m.last[i].CheckedAt != 0 {
				out[i] = m.last[i]
			} else {
				out[i].State = "pending"
			}
		}
	}
	return out
}
