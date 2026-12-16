package session

import (
	"context"
	"sync"
	"time"

	"github.com/hostinger/hcdn-connector/internal/h2srv"
	"github.com/hostinger/hcdn-connector/internal/proto"
)

// Reach scopes beyond the edge's own (proto.VisibleScopePop and
// proto.VisibleScopeNode).
const (
	// ScopeSession: a session is ready, but no edge confirmed presence (an
	// edge without the visible feature, or the visible wait ran out).
	ScopeSession = "session"
)

// DefaultVisibleWait is how long WaitReachable waits for a visible signal
// after a session is ready on an edge that advertises the feature.
const DefaultVisibleWait = 3 * time.Second

// Reach says how the tunnel became reachable.
type Reach struct {
	Scope    string // proto.VisibleScopePop, proto.VisibleScopeNode or ScopeSession
	Pop      string // PoP of the session that decided it
	EdgeNode string
	At       time.Time
}

// reachLatch keeps the first event of each kind for the run. Supervisors
// come and go with reselection, so waiters watch the Manager, not them.
type reachLatch struct {
	mu       sync.Mutex
	visible  *Reach        // first visible signal
	plain    *Reach        // first ready session on an edge without the feature
	featured *Reach        // first ready session on an edge with the feature
	short    string        // first valid short link, from any session's visible
	changed  chan struct{} // closed and replaced on every first event
}

func newReachLatch() *reachLatch { return &reachLatch{changed: make(chan struct{})} }

func (l *reachLatch) set(slot **Reach, r Reach) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if *slot != nil {
		return
	}
	*slot = &r
	l.wakeLocked()
}

// setShort keeps the first short link ("": none).
func (l *reachLatch) setShort(short string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if short == "" || l.short != "" {
		return
	}
	l.short = short
	l.wakeLocked()
}

func (l *reachLatch) wakeLocked() {
	close(l.changed)
	l.changed = make(chan struct{})
}

// noteHello records a ready session.
func (m *Manager) noteHello(pop string, h h2srv.Hello) {
	r := Reach{Scope: ScopeSession, Pop: pop, EdgeNode: h.EdgeNode, At: time.Now()}
	if h.HasEdgeFeature(proto.EdgeFeatureVisible) {
		m.reach.set(&m.reach.featured, r)
	} else {
		m.reach.set(&m.reach.plain, r)
	}
}

// noteVisible records an edge's visible signal and its short link.
func (m *Manager) noteVisible(pop string, v h2srv.Visible) {
	m.reach.setShort(v.ShortURL)
	m.reach.set(&m.reach.visible, Reach{Scope: v.Scope, Pop: pop, EdgeNode: v.EdgeNode, At: v.At})
}

// WaitShortURL returns the first valid short link any session's edge sent
// (h2srv.Caller.Short), at once when it has one, or blocks until one comes;
// it returns ctx.Err() when ctx ends first. It works before Run.
func (m *Manager) WaitShortURL(ctx context.Context) (string, error) {
	m.Init()
	l := m.reach
	for {
		l.mu.Lock()
		short, ch := l.short, l.changed
		l.mu.Unlock()
		if short != "" {
			return short, nil
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// WaitReachable blocks until the tunnel is reachable, at the first of: a
// visible signal on any session; a ready session on an edge without the
// visible feature; or visibleWait after the first ready session on an edge
// with it. It returns ctx.Err() when ctx ends first. It works before Run.
func (m *Manager) WaitReachable(ctx context.Context, visibleWait time.Duration) (Reach, error) {
	m.Init()
	if visibleWait <= 0 {
		visibleWait = DefaultVisibleWait
	}
	l := m.reach
	for {
		l.mu.Lock()
		visible, plain, featured, ch := l.visible, l.plain, l.featured, l.changed
		l.mu.Unlock()
		switch {
		case visible != nil:
			return *visible, nil
		case plain != nil:
			return *plain, nil
		}
		var timeout <-chan time.Time
		stop := func() bool { return false }
		if featured != nil {
			left := time.Until(featured.At.Add(visibleWait))
			if left <= 0 {
				m.Log.Warn("edge did not confirm presence", "pop", featured.Pop, "edge_node", featured.EdgeNode,
					"visible_wait", visibleWait.String())
				return *featured, nil
			}
			t := time.NewTimer(left)
			timeout, stop = t.C, t.Stop
		}
		select {
		case <-ch:
		case <-timeout:
		case <-ctx.Done():
			stop()
			return Reach{}, ctx.Err()
		}
		stop()
	}
}
