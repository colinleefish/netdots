package monitor

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type Manager struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	path    string
	config  Config
	paused  bool
	workers [Size]*worker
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
	m := &Manager{ctx: ctx, cancel: cancel, path: path}
	m.apply(c)
	return m, nil
}

func (m *Manager) Load() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.config
	c.Slots = slices.Clone(c.Slots)
	return c
}

func (m *Manager) Save(c Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.ctx.Err(); err != nil {
		return err
	}
	c.Slots = slices.Clone(c.Slots)
	if err := c.validate(); err != nil {
		return err
	}
	if err := writeConfig(m.path, c); err != nil {
		return err
	}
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
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.ctx.Err(); err != nil {
		return err
	}
	m.paused = paused
	m.apply(m.config)
	return nil
}

func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancel()
	m.apply(m.config)
}

// apply runs under mu. Join each affected worker before launching its replacement.
// Workers only publish to their own atomic slot and never need the manager lock.
func (m *Manager) apply(c Config) {
	for i, s := range c.Slots {
		enabled := s.Enabled && !m.paused && m.ctx.Err() == nil
		if old := m.workers[i]; old != nil {
			if enabled && m.config.Slots[i] == s {
				continue
			}
			old.cancel()
			<-old.done
			m.workers[i] = nil
		}
		if enabled {
			ctx, cancel := context.WithCancel(m.ctx)
			w := &worker{cancel: cancel, done: make(chan struct{})}
			m.workers[i] = w
			go w.run(ctx, s)
		}
	}
	m.config = c
}

func (w *worker) run(ctx context.Context, s Slot) {
	defer close(w.done)
	ticker := time.NewTicker(time.Duration(s.IntervalMS) * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		r := check(ctx, s)
		w.latest.Store(&r)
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
	out := make([]Result, Size)
	for i, s := range m.config.Slots {
		switch {
		case s == (Slot{}):
			out[i].State = "empty"
		case !s.Enabled:
			out[i].State = "disabled"
		case m.paused:
			out[i].State = "paused"
		case m.workers[i] == nil:
			out[i].State = "stopped"
		default:
			if r := m.workers[i].latest.Load(); r != nil {
				out[i] = *r
			} else {
				out[i].State = "pending"
			}
		}
	}
	return out
}
