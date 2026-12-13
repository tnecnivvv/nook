package tile

import (
	"log"

	"nook/internal/stack"
	"nook/internal/win"
)

// Stack returns the stack the tile shows.
func (t *Tile) Stack() *stack.Stack { return t.stack }

// Rect returns the tile in screen pixels.
func (t *Tile) Rect() win.Rect {
	return win.Rect{Left: t.x, Top: t.y, Right: t.x + t.size, Bottom: t.y + t.size}
}

// DPI returns the dpi of the monitor the tile is on.
func (t *Tile) DPI() uint32 { return t.dpi }

// Lift puts the tile and its label at the top of the z-order while a popup is open from it, so it stays clear above the veil, and back to its place afterwards.
func (t *Tile) Lift(on bool) {
	if on {
		t.m.lifted = t
	} else if t.m.lifted == t {
		t.m.lifted = nil
	}
	// a popup that dissolved its stack zooms out after the tile is gone.
	if t.hwnd == 0 {
		return
	}
	if err := win.SetWindowPos(t.hwnd, t.m.zAfter(t), 0, 0, 0, 0, win.SwpNoMove|win.SwpNoSize|win.SwpNoActivate); err != nil {
		log.Printf("tile %s lift: %v", t.stack.ID, err)
	}
}

// Renamed draws the label again after the stack got a new name; an empty name removes it.
func (t *Tile) Renamed() {
	t.label.destroy()
	t.label = nil
	if err := t.newLabel(); err != nil {
		log.Printf("tile %s label: %v", t.stack.ID, err)
	}
	if t.m.iconsShown {
		t.label.show()
	}
}

// Refresh loads the mini icons again after the stack's shortcuts changed.
func (t *Tile) Refresh() {
	t.loadIcons()
	win.InvalidateRect(t.hwnd)
}
