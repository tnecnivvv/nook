package tile

import (
	"log"

	"nook/internal/stack"
	"nook/internal/win"
)

// NewStack makes an empty stack with a tile in the first free grid cell.
// It does nothing on a nil manager.
func (m *Manager) NewStack() {
	if m == nil {
		return
	}
	if err := m.newStack(); err != nil {
		log.Printf("new stack: %v", err)
		m.notify("The stack could not be created.")
	}
}

func (m *Manager) newStack() error {
	mons, err := monitors()
	if err != nil {
		return err
	}
	p := primary(mons)
	// readIcons logs its errors and keeps the last grid, which is good enough here.
	_ = m.readIcons(p)
	at := newSpot(p, m.lay, m.centers(nil))
	s, err := stack.Create("")
	if err != nil {
		return err
	}
	// saved right away, tiles without a position are sorted anew by every relayout.
	savePos(s, at)
	t, err := m.newTile(s, at)
	if err != nil {
		if _, e := s.Dissolve(); e != nil {
			log.Printf("new stack %s remove: %v", s.ID, e)
		}
		return err
	}
	m.tiles = append(m.tiles, t)
	return nil
}

// newSpot returns the first free cell on p, from the top right down.
func newSpot(p monitor, lay layout, taken []win.Point) spot {
	at := freeSpots(1, p, lay, taken)[0]
	pos := toPos(at.X, at.Y, p)
	return spot{x: at.X, y: at.Y, dpi: p.dpi, pos: &pos}
}
