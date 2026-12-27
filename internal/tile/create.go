package tile

import (
	"log"
	"strings"
	"time"

	"nook/internal/stack"
	"nook/internal/win"
)

// noStackText is shown when a stack could not be created.
const noStackText = "The stack could not be created."

// NewStack makes an empty stack with a tile in the first free grid cell.
// It does nothing on a nil manager.
func (m *Manager) NewStack() {
	if m == nil {
		return
	}
	if err := m.newStack(); err != nil {
		log.Printf("new stack: %v", err)
		m.notify(noStackText)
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
	_, err = m.addTile(s, at)
	return err
}

// addTile gives a new stack its tile, or dissolves it when that fails.
func (m *Manager) addTile(s *stack.Stack, at spot) (*Tile, error) {
	// saved right away, tiles without a position are sorted anew by every relayout.
	savePos(s, at)
	t, err := m.newTile(s, at)
	if err != nil {
		if _, e := s.Dissolve(); e != nil {
			log.Printf("new stack %s remove: %v", s.ID, e)
		}
		return nil, err
	}
	m.tiles = append(m.tiles, t)
	return t, nil
}

// emptyStack returns a new stack without a tile, or nil after a message.
func (m *Manager) emptyStack() *stack.Stack {
	s, err := stack.Create("")
	if err != nil {
		log.Printf("new stack: %v", err)
		m.notify(noStackText)
		return nil
	}
	return s
}

// stackOnIcon makes a stack of paths with its tile in the cell of an icon.
func (m *Manager) stackOnIcon(ic dragIcon, paths []string) {
	if s := m.emptyStack(); s != nil {
		m.fetchFor(nil, s, paths, func(got stack.Fetched) { m.fill(s, ic, paths, got) })
	}
}

// fill moves paths into the new stack s and shows its tile at an icon.
// When the admin question was declined everything stays, without a message.
func (m *Manager) fill(s *stack.Stack, ic dragIcon, paths []string, got stack.Fetched) {
	added, failed, err := s.Fill(paths, got)
	if err != nil {
		log.Printf("new stack: %v", err)
	}
	if len(s.Items) == 0 {
		if err != nil {
			m.notify(strings.TrimSpace(noStackText + "\n" + addReport(nil, failed)))
		}
		return
	}
	if !m.showFilled(s, ic, added) {
		return
	}
	if report := addReport(added, failed); report != "" {
		m.notify(report)
	}
	m.events.Filled()
}

// showFilled gives the new stack s its tile at an icon.
// It reports whether that worked, added are the shortcuts from the desktop.
func (m *Manager) showFilled(s *stack.Stack, ic dragIcon, added []stack.Added) bool {
	// explorer shows the icons a moment longer, the tile must not dodge them.
	for _, a := range added {
		m.gone[strings.ToLower(a.Path)] = time.Now().Add(goneWait)
	}
	m.lay = m.gone.hide(m.lay, time.Now())
	t, err := m.addTile(s, iconSpot(ic, m.lay, m.centers(nil)))
	if err != nil {
		log.Printf("new stack tile: %v", err)
		clear(m.gone)
		m.notify(noStackText)
		return false
	}
	for _, a := range added {
		win.NotifyDeleted(a.Path)
	}
	t.Check()
	return true
}

// iconSpot returns the cell of an icon, or the nearest free one.
func iconSpot(ic dragIcon, lay layout, taken []win.Point) spot {
	at := win.Point{X: ic.rect.Left, Y: ic.rect.Top}
	size := ic.rect.Right - ic.rect.Left
	if to, ok := snap(win.Point{X: at.X + size/2, Y: at.Y + size/2}, ic.mon, lay, taken); ok {
		at = to
	}
	pos := toPos(at.X, at.Y, ic.mon)
	return spot{x: at.X, y: at.Y, dpi: ic.mon.dpi, pos: &pos}
}

// newSpot returns the first free cell on p, from the top right down.
func newSpot(p monitor, lay layout, taken []win.Point) spot {
	at := freeSpots(1, p, lay, taken)[0]
	pos := toPos(at.X, at.Y, p)
	return spot{x: at.X, y: at.Y, dpi: p.dpi, pos: &pos}
}
