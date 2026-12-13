package tile

import (
	"errors"
	"log"

	"nook/internal/desktop"
	"nook/internal/win"
)

// mouseMove shows the hover look and, while the button is down, starts or continues a drag.
func (t *Tile) mouseMove() {
	if !t.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: t.hwnd}); err != nil {
			log.Printf("tile track mouse: %v", err)
		}
		t.tracking = true
	}
	if !t.hover {
		t.hover = true
		win.InvalidateRect(t.hwnd)
		if t.m.hovered != nil {
			t.m.hovered(t)
		}
	}
	// the tile of an open popup stays where the popup expects it.
	if !t.pressed || t == t.m.lifted {
		return
	}
	cur, err := win.GetCursorPos()
	if err != nil {
		return
	}
	if !t.dragging {
		cx, cy := win.GetSystemMetricsForDpi(win.SmCxDrag, t.dpi), win.GetSystemMetricsForDpi(win.SmCyDrag, t.dpi)
		if !pastThreshold(t.down, cur, cx, cy) {
			return
		}
		t.dragging = true
		t.from = win.Point{X: t.x, Y: t.y}
		t.grab = newGrab(t.down, t.from, t.size)
	}
	p := t.grab.topLeft(cur, t.size)
	t.move(p.X, p.Y)
}

func (t *Tile) mouseLeave() {
	t.tracking, t.hover = false, false
	win.InvalidateRect(t.hwnd)
}

// mouseDown ends a running slide in its cell and takes the mouse, so the tile keeps getting its moves while dragging; while a question is open it only cancels that.
func (t *Tile) mouseDown() {
	if t.m.cancelQuestion() {
		return
	}
	t.m.closeMenu()
	t.endSlide()
	cur, err := win.GetCursorPos()
	if err != nil {
		return
	}
	t.pressed, t.dragging, t.down = true, false, cur
	win.SetCapture(t.hwnd)
	win.InvalidateRect(t.hwnd)
}

// mouseUp ends a press or a drag; a click without dragging opens the popup.
func (t *Tile) mouseUp() {
	if !t.pressed {
		return
	}
	dragged := t.dragging
	// cleared before ReleaseCapture, so its WM_CAPTURECHANGED finds nothing left to end.
	t.pressed, t.dragging = false, false
	win.ReleaseCapture()
	if dragged {
		t.drop()
	}
	win.InvalidateRect(t.hwnd)
	if !dragged && t.m.open != nil {
		t.m.open(t)
	}
}

// captureLost ends a press or drag when another window took the mouse; a drag snaps like a drop.
func (t *Tile) captureLost() {
	if !t.pressed {
		return
	}
	dragged := t.dragging
	t.pressed, t.dragging = false, false
	if dragged {
		t.drop()
	}
	win.InvalidateRect(t.hwnd)
}

// drop slides the tile into the free grid cell nearest to its center on the monitor under that center and saves the cell; with no free cell it slides back to where the drag began and saves nothing, and while explorer keeps the grid of the old display scaling it saves the tile where it was let go.
func (t *Tile) drop() {
	c := win.Point{X: t.x + t.size/2, Y: t.y + t.size/2}
	mons, err := monitors()
	if err != nil {
		log.Printf("tile %s drop: %v", t.stack.ID, err)
		t.slide(t.from)
		return
	}
	readErr := t.m.readIcons(primary(mons))
	m, err := monitorAt(c)
	if err != nil {
		log.Printf("tile %s drop: %v", t.stack.ID, err)
		t.slide(t.from)
		return
	}
	to := win.Point{X: t.x, Y: t.y}
	// the grid is unknown until the next sign in, and the tile snaps at the next start.
	if !errors.Is(readErr, desktop.ErrScaling) {
		var ok bool
		if to, ok = snap(c, m, t.m.lay, t.m.centers(t)); !ok {
			t.slide(t.from)
			return
		}
		t.slide(to)
	}
	if err := t.stack.SetPos(toPos(to.X, to.Y, m)); err != nil {
		log.Printf("tile %s save position: %v", t.stack.ID, err)
	}
}
