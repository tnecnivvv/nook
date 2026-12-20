package tile

import (
	"log"
	"slices"

	"nook/internal/stack"
	"nook/internal/target"
	"nook/internal/win"
)

// wmChecked tells the hidden window that the checker has states ready.
const wmChecked = win.WmApp + 5

// wmPrograms tells the hidden window that the list of installed programs changed.
const wmPrograms = win.WmApp + 6

// checkKey names a shortcut in the stack of a tile.
type checkKey struct {
	t    *Tile
	file string
}

// states holds what the last check said about the shortcuts of a stack by file name; only dead ones are in it.
type states map[string]target.State

// set keeps the state of a shortcut and reports whether it is a new one; a shortcut that left the stack while it was checked is dropped.
func (s states) set(items []stack.Item, file string, st target.State) bool {
	if s[file] == st || !slices.ContainsFunc(items, func(it stack.Item) bool { return it.File == file }) {
		return false
	}
	if st == target.Alive {
		delete(s, file)
	} else {
		s[file] = st
	}
	return true
}

// Check looks in the background whether the shortcuts still lead somewhere.
// Known missing targets are not searched again, see [Tile.check].
func (t *Tile) Check() { t.check(false) }

// check asks the checker about every shortcut; the last states stay until then.
// Without all windows searches only for targets not known as missing.
func (t *Tile) check(all bool) {
	for i, it := range t.stack.Items {
		search := all || t.states[it.File] != target.Missing
		t.m.checker.Add(checkKey{t: t, file: it.File}, t.stack.ItemPath(i), search)
	}
	t.m.checker.Run()
}

// checkAll checks the shortcuts of every tile with a full search.
func (m *Manager) checkAll() {
	for _, t := range m.tiles {
		t.check(true)
	}
}

// startCheckTimer checks every tile once the list of installed programs stays unchanged for checkSettleMs; every further change starts the wait again.
func (m *Manager) startCheckTimer() {
	if err := win.SetTimer(m.host, checkTimer, checkSettleMs); err != nil {
		log.Printf("tiles check timer: %v", err)
	}
}

// State returns what the last check said about shortcut i.
func (t *Tile) State(i int) target.State { return t.states[t.stack.Items[i].File] }

// takeStates keeps the states that arrived and draws every tile again whose shortcuts got new ones; a tile that is gone is left out.
func (m *Manager) takeStates() {
	var changed []*Tile
	for _, r := range m.checker.Take() {
		t := r.Key.t
		if t.hwnd != 0 && t.states.set(t.stack.Items, r.Key.file, r.State) && !slices.Contains(changed, t) {
			changed = append(changed, t)
		}
	}
	for _, t := range changed {
		win.InvalidateRect(t.hwnd)
		m.checked(t)
	}
}
