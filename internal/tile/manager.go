package tile

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/stack"
	"nook/internal/theme"
)

// Manager owns all tiles and the graphics they share.
type Manager struct {
	instance uintptr
	factory  *d2d.Factory
	lay      layout
	dark     bool
	tiles    []*Tile
}

// New creates a tile for every stack; a tile that fails is logged and left out.
func New(instance uintptr, stacks []*stack.Stack) (*Manager, error) {
	m := &Manager{instance: instance, dark: theme.IsDark()}
	if err := registerClass(instance, tileClass, tileProc); err != nil {
		return nil, err
	}
	if err := m.newGraphics(); err != nil {
		m.Close()
		return nil, err
	}
	mons, err := monitors()
	if err != nil {
		m.Close()
		return nil, err
	}
	m.lay = readLayout(primary(mons))
	for i, at := range spots(stacks, mons, m.lay) {
		t, err := m.newTile(stacks[i], at)
		if err != nil {
			log.Printf("tile %s: %v", stacks[i].ID, err)
			continue
		}
		m.tiles = append(m.tiles, t)
	}
	return m, nil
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
	m.factory.Release()
	m.factory = nil
}

// newGraphics creates the direct2d objects all tiles share.
func (m *Manager) newGraphics() error {
	var err error
	m.factory, err = d2d.NewFactory()
	return err
}
