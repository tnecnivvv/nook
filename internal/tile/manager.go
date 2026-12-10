package tile

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/desktop"
	"nook/internal/stack"
	"nook/internal/theme"
	"nook/internal/win"
)

// Manager owns all tiles and the graphics they share.
type Manager struct {
	instance    uintptr
	factory     *d2d.Factory
	write       *d2d.WriteFactory
	labelFormat *d2d.TextFormat
	labelH      float64 // height of a label in dip
	lay         layout
	dark        bool
	tiles       []*Tile
}

// New creates a tile for every stack; a tile that fails is logged and left out.
func New(instance uintptr, stacks []*stack.Stack) (*Manager, error) {
	m := &Manager{instance: instance, dark: theme.IsDark()}
	if err := registerClass(instance, tileClass, tileProc); err != nil {
		return nil, err
	}
	if err := registerClass(instance, labelClass, labelProc); err != nil {
		return nil, err
	}
	mons, err := monitors()
	if err != nil {
		return nil, err
	}
	p := primary(mons)
	if err := m.newGraphics(p.dpi); err != nil {
		m.Close()
		return nil, err
	}
	m.lay = readLayout(p)
	for i, at := range spots(stacks, mons, m.lay) {
		if at.pos != nil {
			if err := stacks[i].SetPos(*at.pos); err != nil {
				log.Printf("tile %s save position: %v", stacks[i].ID, err)
			}
		}
		t, err := m.newTile(stacks[i], at)
		if err != nil {
			log.Printf("tile %s: %v", stacks[i].ID, err)
			continue
		}
		m.tiles = append(m.tiles, t)
	}
	return m, nil
}

// readIcons reads the desktop icons again, so a drop sees icons moved since the last read; on an error it keeps the last grid.
// Note: a new icon size or spacing also keeps the last grid, because the tiles are still sized for it.
func (m *Manager) readIcons(p monitor) {
	g, err := desktop.Read()
	if err != nil {
		log.Printf("tiles desktop grid: %v", err)
		return
	}
	if float64(g.Icon) != m.lay.icon || g.Cell != m.lay.cell {
		return
	}
	m.lay = newLayout(g, p)
}

// centers returns the center of every tile but skip, at the end of its slide for a sliding tile.
func (m *Manager) centers(skip *Tile) []win.Point {
	var out []win.Point
	for _, t := range m.tiles {
		if t != skip {
			h := t.home()
			out = append(out, win.Point{X: h.X + t.size/2, Y: h.Y + t.size/2})
		}
	}
	return out
}

// Close destroys all tiles and frees the graphics; it does nothing on a nil manager.
func (m *Manager) Close() {
	if m == nil {
		return
	}
	for _, t := range m.tiles {
		t.destroy()
	}
	m.tiles = nil
	m.labelFormat.Release()
	m.write.Release()
	m.factory.Release()
	m.labelFormat, m.write, m.factory = nil, nil, nil
}

// newGraphics creates the direct2d and directwrite objects all tiles share, with the font windows uses for desktop icon names at dpi.
func (m *Manager) newGraphics(dpi uint32) error {
	var err error
	if m.factory, err = d2d.NewFactory(); err != nil {
		return err
	}
	if m.write, err = d2d.NewWriteFactory(); err != nil {
		return err
	}
	family, size, err := win.IconTitleFont(dpi)
	if err != nil {
		log.Printf("tiles label font: %v", err)
		family, size = fallbackFont, fallbackFontSize
	}
	m.labelH = float64(size) * labelEm
	m.labelFormat, err = m.write.NewLabelFormat(family, size)
	return err
}
