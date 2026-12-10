package tile

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/icon"
	"nook/internal/stack"
	"nook/internal/win"
)

// Tile is the glass window of one stack.
type Tile struct {
	m     *Manager
	stack *stack.Stack
	hwnd  uintptr
	dpi   uint32
	size  int32 // width and height in pixels
	x, y  int32 // top left in screen pixels

	target *d2d.Target
	icons  [9]*d2d.Bitmap
	label  *label

	hover    bool // mouse is over the tile
	pressed  bool // left button went down on the tile
	tracking bool // WM_MOUSELEAVE is requested
}

// newTile creates and shows the tile of a stack at a spot.
func (m *Manager) newTile(s *stack.Stack, at spot) (*Tile, error) {
	t := &Tile{m: m, stack: s, dpi: at.dpi, size: px(m.lay.icon, at.dpi), x: at.x, y: at.y}
	if err := t.createWindow(); err != nil {
		t.destroy()
		return nil, err
	}
	// the target draws in pixels, so the whole pixel cells of the grid stay sharp.
	target, err := m.factory.NewTarget(t.hwnd, uint32(t.size), uint32(t.size), 96)
	if err != nil {
		t.destroy()
		return nil, err
	}
	t.target = target
	t.loadIcons()
	if err := t.newLabel(); err != nil {
		log.Printf("tile %s label: %v", s.ID, err)
	}
	show(t.hwnd)
	if t.label != nil {
		t.label.show()
	}
	return t, nil
}

// loadIcons loads the icons of the first nine shortcuts at the cell size; an icon that fails leaves its cell empty.
func (t *Tile) loadIcons() {
	t.freeIcons()
	cell := grid(t.size)[0]
	size := int(cell.Right - cell.Left)
	for i := range min(len(t.stack.Items), len(t.icons)) {
		img, err := icon.Load(t.stack.ItemPath(i), size)
		if err != nil {
			log.Printf("tile %s icon %s: %v", t.stack.ID, t.stack.Items[i].File, err)
			continue
		}
		b, err := t.target.NewBitmap(img.W, img.H, img.Pix)
		if err != nil {
			log.Printf("tile %s icon %s: %v", t.stack.ID, t.stack.Items[i].File, err)
			continue
		}
		t.icons[i] = b
	}
}

func (t *Tile) freeIcons() {
	for i, b := range t.icons {
		b.Release()
		t.icons[i] = nil
	}
}

// destroy frees the graphics and the window right away.
func (t *Tile) destroy() {
	t.label.destroy()
	t.label = nil
	t.freeIcons()
	t.target.Release()
	t.target = nil
	if t.hwnd != 0 {
		hwnd := t.hwnd
		// removed first, so the messages DestroyWindow sends no longer reach the tile.
		delete(tiles, hwnd)
		t.hwnd = 0
		if err := win.DestroyWindow(hwnd); err != nil {
			log.Printf("tile %s destroy: %v", t.stack.ID, err)
		}
	}
}
