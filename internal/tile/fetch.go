package tile

import (
	"log"

	"nook/internal/stack"
	"nook/internal/win"
)

// wmFetched tells the hidden window that a fetch is done.
const wmFetched = win.WmApp + 9

// fetch waits for shortcuts from the public desktop, only one runs at a time.
type fetch struct {
	tile *Tile // takes no clicks meanwhile, nil for a new stack
	done func(stack.Fetched)
	got  chan stack.Fetched
}

// fetchFor moves the shortcuts of the public desktop into s, then runs done.
// windows asks for admin rights, so this happens on a thread of its own.
// Without such shortcuts done runs at once.
func (m *Manager) fetchFor(t *Tile, s *stack.Stack, paths []string, done func(stack.Fetched)) {
	if !stack.NeedsFetch(paths) {
		done(nil)
		return
	}
	f := &fetch{tile: t, done: done, got: make(chan stack.Fetched, 1)}
	m.fetch = f
	host := m.host
	// from the background the question would only blink in the taskbar.
	win.SetForegroundWindow(host)
	go func() {
		f.got <- s.Fetch(host, paths)
		if err := win.PostMessage(host, wmFetched, 0, 0); err != nil {
			log.Printf("stack %s fetched: %v", s.ID, err)
		}
	}()
}

// fetched runs what waits for the shortcuts.
func (m *Manager) fetched() {
	if f := m.fetch; f != nil {
		m.fetch = nil
		f.done(<-f.got)
	}
}

// fetching reports whether t waits for shortcuts from the public desktop.
func (t *Tile) fetching() bool {
	return t.m.fetch != nil && t.m.fetch.tile == t
}
