package tile

import (
	"log"
	"time"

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

	hover    bool      // mouse is over the tile
	pressed  bool      // left button went down on the tile
	dragging bool      // the press moved past the drag threshold
	tracking bool      // WM_MOUSELEAVE is requested
	down     win.Point // cursor where the button went down
	grab     grab      // where the mouse holds the tile while dragging
	from     win.Point // top left where the drag began

	sliding   bool      // the tile slides into its cell
	slideFrom win.Point // top left where the slide began
	slideTo   win.Point // top left where the slide ends
	slideAt   time.Time // when the slide began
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
	if m.iconsShown {
		t.setVisible(true)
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

// move puts the tile and its label at x, y without changing the size.
func (t *Tile) move(x, y int32) {
	// set before SetWindowPos: a dpi change inside it moves the tile again, and that position must win.
	t.x, t.y = x, y
	if err := win.SetWindowPos(t.hwnd, 0, x, y, 0, 0, win.SwpNoSize|win.SwpNoZOrder|win.SwpNoActivate); err != nil {
		log.Printf("tile %s move: %v", t.stack.ID, err)
	}
	t.label.follow()
}

// dpiChanged resizes the tile for a new dpi: at the rectangle windows suggests while dragging, so the tile stays under the mouse, and at the same top left otherwise.
func (t *Tile) dpiChanged(dpi uint32, suggested win.Rect) {
	if dpi == t.dpi {
		return
	}
	if t.dragging {
		t.resize(dpi, suggested.Left, suggested.Top)
		return
	}
	t.resize(dpi, t.x, t.y)
	// a scaling change moves saved positions too, because they are kept in dip.
	t.m.placeAll()
}

// resize sizes the window, the target, the icons and the label for dpi and the desktop icon size, and puts the tile at x, y.
func (t *Tile) resize(dpi uint32, x, y int32) {
	t.dpi, t.size, t.x, t.y = dpi, px(t.m.lay.icon, dpi), x, y
	if err := win.SetWindowPos(t.hwnd, 0, x, y, t.size, t.size, win.SwpNoZOrder|win.SwpNoActivate); err != nil {
		log.Printf("tile %s resize: %v", t.stack.ID, err)
	}
	if err := t.target.Resize(uint32(t.size), uint32(t.size)); err != nil {
		log.Printf("tile %s resize target: %v", t.stack.ID, err)
	}
	t.loadIcons()
	if t.label != nil {
		if err := t.label.draw(); err != nil {
			log.Printf("tile %s label: %v", t.stack.ID, err)
		}
	}
	win.InvalidateRect(t.hwnd)
}

// place puts the tile at a spot, resized first when the spot has another dpi or the desktop icons another size.
func (t *Tile) place(at spot) {
	if at.dpi != t.dpi || px(t.m.lay.icon, at.dpi) != t.size {
		t.resize(at.dpi, at.x, at.y)
		return
	}
	t.move(at.x, at.y)
}

// setVisible shows or hides the tile and its label; a shown tile takes its z-order place through keepZ.
func (t *Tile) setVisible(on bool) {
	if !on {
		t.label.hide()
		win.ShowWindow(t.hwnd, win.SwHide)
		return
	}
	show(t.hwnd)
	t.label.show()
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
