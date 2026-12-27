package tile

import (
	"log"

	"nook/internal/win"
)

// given is a shortcut that windows dropped on another program.
type given struct {
	from *Tile
	file string
}

// GaveOut takes a shortcut out of the stack once its file is gone.
// What the other program reports does not count, nook never deletes the file.
// It looks now and again after a moment; taken runs like in [Tile.Remove].
func (t *Tile) GaveOut(file string, taken func()) {
	if t.hwnd == 0 || t.lost(file, taken) {
		return
	}
	t.m.given = append(t.m.given, given{t, file})
	if err := win.SetTimer(t.m.host, givenTimer, givenMs); err != nil {
		log.Printf("tile %s given timer: %v", t.stack.ID, err)
	}
}

// lost drops the entry of a file that is gone and reports whether it was.
func (t *Tile) lost(file string, taken func()) bool {
	gone, err := t.stack.Lost(file)
	if err != nil {
		log.Printf("tile %s lost %s: %v", t.stack.ID, file, err)
	}
	if gone {
		t.left(file, nil, nil, taken)
	}
	return gone
}

// checkGiven looks once more for the files that other programs got.
// An open popup still shows the entries, so its tile waits until it closes.
func (m *Manager) checkGiven() {
	if m.busy || m.out != nil || m.drag.running() {
		return
	}
	list := m.given
	m.given = nil
	for _, g := range list {
		switch {
		case g.from.hwnd == 0:
		case g.from == m.lifted || g.from.pressed:
			m.given = append(m.given, g)
		default:
			g.from.lost(g.file, func() {})
		}
	}
	if len(m.given) == 0 {
		win.KillTimer(m.host, givenTimer)
	}
}
