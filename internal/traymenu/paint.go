package traymenu

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// sizes in dip.
const (
	pad        = 4
	rowHeight  = 32
	inset      = 12
	iconSize   = 16
	iconGap    = 12
	textSize   = 14
	lineGap    = 4
	radius     = 4
	slide      = 8
	anchorGap  = 8
	menuWidth  = 200
	headerTop  = pad
	lineTop    = headerTop + rowHeight + lineGap
	quitTop    = lineTop + 1 + lineGap
	menuHeight = quitTop + rowHeight + pad
)

// powerGlyph is the power symbol in segoe fluent icons.
const powerGlyph = ""

// palette holds the windows 11 colors for one theme.
type palette struct{ text, secondary, hover, pressed, line d2d.ColorF }

var (
	darkPalette = palette{
		text:      d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
		secondary: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.6},
		hover:     d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		pressed:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.04},
		line:      d2d.ColorF{R: 1, G: 1, B: 1, A: 0.08},
	}
	lightPalette = palette{
		text:      d2d.ColorF{A: 0.89},
		secondary: d2d.ColorF{A: 0.62},
		hover:     d2d.ColorF{A: 0.04},
		pressed:   d2d.ColorF{A: 0.02},
		line:      d2d.ColorF{A: 0.06},
	}
)

// quitRect is the quit row in dip.
func quitRect() d2d.RectF {
	return d2d.RectF{Left: pad, Top: quitTop, Right: menuWidth - pad, Bottom: quitTop + rowHeight}
}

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
	header := d2d.RectF{Left: pad + inset, Top: headerTop, Right: menuWidth - pad - inset, Bottom: headerTop + rowHeight}
	err := t.DrawText(m.title, m.gfx.text, header, p.secondary)
	t.FillRect(d2d.RectF{Left: pad, Top: lineTop, Right: menuWidth - pad, Bottom: lineTop + 1}, p.line)
	q := quitRect()
	switch {
	case m.pressed && m.hover:
		t.FillRoundedRect(q, radius, p.pressed)
	case m.hover || m.focus:
		t.FillRoundedRect(q, radius, p.hover)
	}
	icon := d2d.RectF{Left: q.Left + inset, Top: q.Top, Right: q.Left + inset + iconSize, Bottom: q.Bottom}
	if e := t.DrawText(powerGlyph, m.gfx.icon, icon, p.text); err == nil {
		err = e
	}
	text := d2d.RectF{Left: icon.Right + iconGap, Top: q.Top, Right: q.Right - inset, Bottom: q.Bottom}
	if e := t.DrawText("Quit", m.gfx.text, text, p.text); err == nil {
		err = e
	}
	if e := t.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		log.Printf("tray menu paint: %v", err)
	}
}
