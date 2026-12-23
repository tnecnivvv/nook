package glassmenu

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// palette holds the windows 11 colors for one theme.
// outline and the knobs are for switches.
type palette struct{ text, secondary, hover, pressed, line, outline, knobOff, knobOn d2d.ColorF }

var (
	darkPalette = palette{
		text:      d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
		secondary: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.6},
		hover:     d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		pressed:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.04},
		line:      d2d.ColorF{R: 1, G: 1, B: 1, A: 0.08},
		outline:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.54},
		knobOff:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.79},
		knobOn:    d2d.ColorF{A: 1},
	}
	lightPalette = palette{
		text:      d2d.ColorF{A: 0.89},
		secondary: d2d.ColorF{A: 0.62},
		hover:     d2d.ColorF{A: 0.04},
		pressed:   d2d.ColorF{A: 0.02},
		line:      d2d.ColorF{A: 0.06},
		outline:   d2d.ColorF{A: 0.45},
		knobOff:   d2d.ColorF{A: 0.61},
		knobOn:    d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
	}
)

// paint draws the menu in WM_PAINT.
func (m *Menu) paint() {
	var ps win.PaintStruct
	win.BeginPaint(m.hwnd, &ps)
	defer win.EndPaint(m.hwnd, &ps)
	if m.gfx == nil || m.gfx.target == nil {
		return
	}
	p := lightPalette
	if m.dark {
		p = darkPalette
	}
	t := m.gfx.target
	t.BeginDraw()
	t.Clear(d2d.ColorF{})
	var err error
	if m.rows.header {
		header := d2d.RectF{Left: pad + inset, Top: pad - textLift, Right: m.rows.width() - pad - inset, Bottom: pad + rowHeight - textLift}
		err = t.DrawText(m.header, m.gfx.text, header, p.secondary)
		t.FillRect(m.rows.line(0), p.line)
	}
	for _, i := range m.rows.lines {
		t.FillRect(m.rows.line(i), p.line)
	}
	for i := range m.items {
		if e := m.paintRow(i, p); err == nil {
			err = e
		}
	}
	if e := t.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		log.Printf("menu paint: %v", err)
	}
}

// paintRow draws row i, on a plate while it is hovered, pressed or selected.
func (m *Menu) paintRow(i int, p palette) error {
	t, q := m.gfx.target, m.rows.rect(i)
	switch {
	case m.pressed == i && m.hover == i:
		t.FillRoundedRect(q, radius, p.pressed)
	case m.hover == i || m.focus == i:
		t.FillRoundedRect(q, radius, p.hover)
	}
	icon := d2d.RectF{Left: q.Left + inset, Top: q.Top, Right: q.Left + inset + iconSize, Bottom: q.Bottom}
	err := t.DrawText(m.items[i].Glyph, m.gfx.icon, icon, p.text)
	text := d2d.RectF{Left: icon.Right + iconGap, Top: q.Top - textLift, Right: q.Right - inset, Bottom: q.Bottom - textLift}
	if m.items[i].On != nil {
		m.paintSwitch(q, m.on[i], p)
		text.Right -= switchWidth + iconGap
	}
	if e := t.DrawText(m.items[i].Text, m.gfx.text, text, p.text); err == nil {
		err = e
	}
	return err
}
