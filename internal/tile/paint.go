package tile

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/target"
	"nook/internal/win"
)

// deadAlpha is the opacity of the mini icon of a shortcut that leads nowhere.
const deadAlpha = 0.45

// tints are the colors laid over the acrylic: hover lightens, pressing darkens.
type tints struct{ rest, hover, pressed d2d.ColorF }

var (
	darkTints = tints{
		rest:    d2d.ColorF{A: 0.12},
		hover:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		pressed: d2d.ColorF{A: 0.24},
	}
	lightTints = tints{
		rest:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.10},
		hover:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.22},
		pressed: d2d.ColorF{A: 0.06},
	}
)

// tint returns the color over the acrylic for the current theme and mouse state.
func (t *Tile) tint() d2d.ColorF {
	p := lightTints
	if t.m.dark {
		p = darkTints
	}
	switch {
	case t.pressed:
		return p.pressed
	case t.hover:
		return p.hover
	}
	return p.rest
}

// paint draws the tint and the mini icons in WM_PAINT.
func (t *Tile) paint() {
	var ps win.PaintStruct
	win.BeginPaint(t.hwnd, &ps)
	defer win.EndPaint(t.hwnd, &ps)
	if t.target == nil {
		return
	}
	t.target.BeginDraw()
	t.target.Clear(t.tint())
	cells := grid(t.size)
	for i, b := range t.icons {
		if b == nil {
			continue
		}
		alpha := float32(1)
		if t.states[t.files[i]] != target.Alive {
			alpha = deadAlpha
		}
		t.target.DrawBitmap(b, iconRect(cells[i], b.W, b.H), alpha)
	}
	if err := t.target.EndDraw(); err != nil {
		log.Printf("tile %s paint: %v", t.stack.ID, err)
	}
}
