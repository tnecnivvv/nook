package tile

import (
	"log"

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
	}
	if !t.pressed {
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
		t.grab = newGrab(t.down, win.Point{X: t.x, Y: t.y}, t.size)
	}
	p := t.grab.topLeft(cur, t.size)
	t.move(p.X, p.Y)
}

func (t *Tile) mouseLeave() {
	t.tracking, t.hover = false, false
	win.InvalidateRect(t.hwnd)
}

// mouseDown takes the mouse, so the tile keeps getting its moves while dragging.
func (t *Tile) mouseDown() {
	cur, err := win.GetCursorPos()
	if err != nil {
		return
	}
	t.pressed, t.dragging, t.down = true, false, cur
	win.SetCapture(t.hwnd)
	win.InvalidateRect(t.hwnd)
}

// mouseUp ends a press or a drag; a click does nothing yet.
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
}

// captureLost ends a press or drag when another window took the mouse, keeping the tile where it is.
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

// drop pulls the tile fully into the work area of the monitor under its center and saves the position.
func (t *Tile) drop() {
	m, err := monitorAt(win.Point{X: t.x + t.size/2, Y: t.y + t.size/2})
	if err != nil {
		log.Printf("tile %s drop: %v", t.stack.ID, err)
		return
	}
	x, y := clamp(t.x, t.y, t.size, m.work)
	t.move(x, y)
	if err := t.stack.SetPos(toPos(x, y, m)); err != nil {
		log.Printf("tile %s save position: %v", t.stack.ID, err)
	}
}
