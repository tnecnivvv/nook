package tile

import (
	"log"

	"nook/internal/win"
)

// mouseMove shows the hover look and asks windows for WM_MOUSELEAVE.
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
}

func (t *Tile) mouseLeave() {
	t.tracking, t.hover, t.pressed = false, false, false
	win.InvalidateRect(t.hwnd)
}

func (t *Tile) mouseDown() {
	t.pressed = true
	win.InvalidateRect(t.hwnd)
}

// mouseUp ends the pressed look; a click does nothing yet.
func (t *Tile) mouseUp() {
	if t.pressed {
		t.pressed = false
		win.InvalidateRect(t.hwnd)
	}
}
