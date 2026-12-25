package dialog

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// look of the buttons in dip.
const (
	radius    = 4
	rimSize   = 1
	ringReach = 4 // from the button to the outer edge of the ring
	ringSize  = 2
)

// palette holds the colors of one theme.
type palette struct{ tint, text, danger, button, hover, pressed, rim, ring d2d.ColorF }

var (
	darkPalette = palette{
		text:    d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
		danger:  d2d.ColorF{R: 1, G: 0.541, B: 0.502, A: 1},
		button:  d2d.ColorF{R: 1, G: 1, B: 1, A: 0.09},
		hover:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.15},
		pressed: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		rim:     d2d.ColorF{R: 1, G: 1, B: 1, A: 0.14},
		ring:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.70},
	}
	// the tint is the one of the popup.
	lightPalette = palette{
		tint:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.30},
		text:    d2d.ColorF{A: 0.89},
		danger:  d2d.ColorF{R: 0.702, G: 0.149, B: 0.118, A: 1},
		button:  d2d.ColorF{R: 1, G: 1, B: 1, A: 0.60},
		hover:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.85},
		pressed: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.40},
		rim:     d2d.ColorF{A: 0.14},
		ring:    d2d.ColorF{A: 0.60},
	}
)

// paint draws the dialog in WM_PAINT.
func (d *Dialog) paint() {
	var ps win.PaintStruct
	win.BeginPaint(d.hwnd, &ps)
	defer win.EndPaint(d.hwnd, &ps)
	if d.gfx == nil || d.gfx.target == nil {
		return
	}
	p := lightPalette
	if d.dark {
		p = darkPalette
	}
	action := p.text
	if d.q.Danger {
		action = p.danger
	}
	no := d.q.Cancel
	if no == "" {
		no = "Cancel"
	}
	t := d.gfx.target
	t.BeginDraw()
	t.Clear(p.tint)
	err := t.DrawText(d.q.Title, d.gfx.title, d.l.titleRect(), p.text)
	for _, e := range []error{
		t.DrawText(d.q.Text, d.gfx.text, d.l.textRect(), p.text),
		d.paintButton(actionButton, d.q.Action, action, p),
		d.paintButton(cancelButton, no, p.text, p),
		t.EndDraw(),
	} {
		if err == nil {
			err = e
		}
	}
	if err != nil {
		log.Printf("dialog paint: %v", err)
	}
}

// paintButton draws button i with its text in color c, and with a ring around it while it has the focus.
func (d *Dialog) paintButton(i int, text string, c d2d.ColorF, p palette) error {
	t, r, fill := d.gfx.target, d.l.button(i), p.button
	switch {
	case d.pressed == i && d.hover == i:
		fill = p.pressed
	case d.hover == i:
		fill = p.hover
	}
	t.FillRoundedRect(r, radius, fill)
	rim := d.l.line(rimSize)
	t.DrawRoundedRect(grow(r, -rim/2), radius, rim, p.rim)
	if d.focus == i {
		ring := d.l.line(ringSize)
		out := d.l.whole(ringReach) - ring/2
		t.DrawRoundedRect(grow(r, out), radius+out, ring, p.ring)
	}
	return t.DrawText(text, d.gfx.button, d.l.label(i), c)
}

// grow moves every edge of r outwards by v.
func grow(r d2d.RectF, v float32) d2d.RectF {
	return d2d.RectF{Left: r.Left - v, Top: r.Top - v, Right: r.Right + v, Bottom: r.Bottom + v}
}
