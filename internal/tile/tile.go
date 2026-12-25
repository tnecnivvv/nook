package tile

import (
	"log"
	"time"

	"nook/internal/d2d"
	"nook/internal/drop"
	"nook/internal/msgwin"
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
	files  [9]string // shortcuts the icons belong to
	label  *label

	iconSeq   int // number of the last loadIcons call
	iconsLeft int // icons the last loadIcons call still waits for

	states states

	hover    bool      // mouse is over the tile
	pressed  bool      // left button went down on the tile
	dragging bool      // the press moved past the drag threshold
	tracking bool      // WM_MOUSELEAVE is requested
	down     win.Point // cursor where the button went down
	grab     grab      // where the mouse holds the tile while dragging
	from     win.Point // top left where the drag began

	anim msgwin.Animation // steps the slide and the swell

	sliding   bool      // the tile slides into its cell
	slideFrom win.Point // top left where the slide began
	slideTo   win.Point // top left where the slide ends
	slideAt   time.Time // when the slide began

	over      bool      // shortcuts the stack can take are dragged over the tile
	swelling  bool      // the tile grows or shrinks
	swell     int32     // pixels the window is larger now on every side
	swellFrom int32     // swell where the growing or shrinking began
	swellAt   time.Time // when it began
	dropped   []string  // shortcuts let go over the tile and not moved yet
}

// newTile creates and shows the tile of a stack at a spot.
func (m *Manager) newTile(s *stack.Stack, at spot) (*Tile, error) {
	t := &Tile{m: m, stack: s, dpi: at.dpi, size: px(m.lay.icon, at.dpi), x: at.x, y: at.y, states: states{}}
	if err := t.createWindow(); err != nil {
		t.destroy()
		return nil, err
	}
	// 96 dpi, the target draws in pixels.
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

// move puts the tile and its label at x, y without changing the size.
func (t *Tile) move(x, y int32) {
	// set first, a dpi change inside SetWindowPos moves the tile again.
	t.x, t.y = x, y
	if err := win.SetWindowPos(t.hwnd, 0, x-t.swell, y-t.swell, 0, 0, win.SwpNoSize|win.SwpNoZOrder|win.SwpNoActivate); err != nil {
		log.Printf("tile %s move: %v", t.stack.ID, err)
	}
	t.label.follow()
}

// dpiChanged resizes the tile for a new dpi.
// While dragging it takes the suggested place, which stays under the mouse.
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

// resize puts the tile at x, y in the size for dpi and the desktop icons.
func (t *Tile) resize(dpi uint32, x, y int32) {
	t.swelling = false
	t.dpi, t.size, t.x, t.y, t.swell = dpi, px(t.m.lay.icon, dpi), x, y, 0
	t.fit()
	t.loadIcons()
	if t.label != nil {
		if err := t.label.draw(); err != nil {
			log.Printf("tile %s label: %v", t.stack.ID, err)
		}
	}
	win.InvalidateRect(t.hwnd)
}

// fit sizes the window and the target for size and swell.
func (t *Tile) fit() {
	edge := t.size + 2*t.swell
	if err := win.SetWindowPos(t.hwnd, 0, t.x-t.swell, t.y-t.swell, edge, edge, win.SwpNoZOrder|win.SwpNoActivate); err != nil {
		log.Printf("tile %s resize: %v", t.stack.ID, err)
	}
	if err := t.target.Resize(uint32(edge), uint32(edge)); err != nil {
		log.Printf("tile %s resize target: %v", t.stack.ID, err)
	}
}

// place puts the tile at a spot, resized when its size changes there.
func (t *Tile) place(at spot) {
	if at.dpi != t.dpi || px(t.m.lay.icon, at.dpi) != t.size {
		t.resize(at.dpi, at.x, at.y)
		return
	}
	t.move(at.x, at.y)
}

// setVisible shows or hides the tile and its label.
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
		drop.Revoke(hwnd)
		// removed first, DestroyWindow still sends messages.
		delete(tiles, hwnd)
		t.hwnd = 0
		if err := win.DestroyWindow(hwnd); err != nil {
			log.Printf("tile %s destroy: %v", t.stack.ID, err)
		}
	}
}
