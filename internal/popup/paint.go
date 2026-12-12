package popup

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// look of the veil and the entries, in dip where it is a size.
const (
	scrimDim   = 0.30 // black over the desktop when the popup is fully open
	hoverScale = 1.05
	pressScale = 0.95
	ringRadius = 18
	hintText   = "Couldn't open"
	hintLift   = 0.8 // how far the capitals of the hint sit below the middle of their line
)

// palette holds the colors of one theme.
type palette struct {
	tint, text                  d2d.ColorF
	plateTop, plateBottom, edge d2d.ColorF
	press, ring, bar            d2d.ColorF
	hint, hintText              d2d.ColorF
}

var (
	lightPalette = palette{
		tint:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.30},
		text:        d2d.ColorF{A: 0.89},
		plateTop:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.55},
		plateBottom: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.30},
		edge:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.35},
		press:       d2d.ColorF{A: 0.08},
		ring:        d2d.ColorF{A: 0.60},
		bar:         d2d.ColorF{A: 0.35},
		hint:        d2d.ColorF{A: 0.70},
		hintText:    d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
	}
	darkPalette = palette{
		tint:        d2d.ColorF{},
		text:        d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
		plateTop:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.14},
		plateBottom: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		edge:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.18},
		press:       d2d.ColorF{A: 0.08},
		ring:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.70},
		bar:         d2d.ColorF{R: 1, G: 1, B: 1, A: 0.35},
		hint:        d2d.ColorF{A: 0.50},
		hintText:    d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
	}
)

func (p *Popup) palette() palette {
	if p.dark {
		return darkPalette
	}
	return lightPalette
}

// fade returns c with its alpha times a.
func fade(c d2d.ColorF, a float32) d2d.ColorF {
	c.A *= a
	return c
}

// paintScrim lays the black over the desktop, as dark as the popup is open.
func (p *Popup) paintScrim() {
	var ps win.PaintStruct
	win.BeginPaint(p.scrim, &ps)
	defer win.EndPaint(p.scrim, &ps)
	if p.gfx == nil {
		return
	}
	t := p.gfx.scrim
	t.BeginDraw()
	t.Clear(d2d.ColorF{A: float32(scrimDim * p.e)})
	if err := t.EndDraw(); err != nil {
		log.Printf("popup veil paint: %v", err)
	}
}

// paintPanel draws the tint, the title, the entries and the scroll bar, zoomed and faded by how far the popup is open.
func (p *Popup) paintPanel() {
	var ps win.PaintStruct
	win.BeginPaint(p.panel, &ps)
	defer win.EndPaint(p.panel, &ps)
	if p.gfx == nil {
		return
	}
	pal := p.palette()
	t := p.gfx.panel
	alpha := float32(p.e)
	v := zoomView(p.e, p.ax, p.ay)
	t.BeginDraw()
	t.Clear(pal.tint)
	t.SetTransform(v.s, v.x, v.y)
	err := p.drawTitle(pal, alpha)
	t.PushClip(p.g.clip())
	for i := range p.names {
		if e := p.drawEntry(i, v, pal, alpha); err == nil {
			err = e
		}
	}
	t.PopClip()
	t.SetTransform(v.s, v.x, v.y)
	p.drawBar(pal, alpha)
	t.SetTransform(1, 0, 0)
	if e := t.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		log.Printf("popup paint: %v", err)
	}
}

// drawTitle draws the stack's name, or a dimmed placeholder for a stack without one.
func (p *Popup) drawTitle(pal palette, alpha float32) error {
	name, c := p.a.Stack().Name, pal.text
	if name == "" {
		name, c = "Untitled", fade(c, 0.5)
	}
	return p.gfx.panel.DrawText(name, p.titleFormat, p.g.title(), fade(c, alpha))
}

// drawBar draws the thumb of the scroll bar while it shows, wide while the mouse is over the bar or holds the thumb.
func (p *Popup) drawBar(pal palette, alpha float32) {
	if !p.barOn {
		return
	}
	_, thumb, ok := bar(p.g, p.scroll, p.barWide || p.dragging)
	if !ok {
		return
	}
	r := snap(thumb, 0, p.dpi)
	p.gfx.panel.FillRoundedRect(r, (r.Right-r.Left)/2, fade(pal.bar, alpha))
}

// drawEntry draws the plate, the icon, the name and the focus ring of entry i, skipping entries scrolled out of sight; a hovered plate grows and a pressed one shrinks and darkens, and the hint takes the place of the name after a failed start.
func (p *Popup) drawEntry(i int, v view, pal palette, alpha float32) error {
	t := p.gfx.panel
	pl, lb := p.g.plate(i), p.g.label(i)
	c := p.g.clip()
	// scrolled by whole pixels, so icons and names look the same at every offset.
	scroll := whole(p.scroll, p.dpi)
	if lb.Bottom-scroll < c.Top || pl.Top-scroll > c.Bottom {
		return nil
	}
	sv := v.shift(0, -scroll)
	scale, pressed := float32(1), p.pressed == i && p.hover == i
	switch {
	case pressed:
		scale = pressScale
	case p.hover == i && p.pressed < 0:
		scale = hoverScale
	}
	pv := sv.around((pl.Left+pl.Right)/2, (pl.Top+pl.Bottom)/2, scale)
	t.SetTransform(pv.s, pv.x, pv.y)
	t.FillRoundedRectGradient(pl, plateRadius, p.gfx.plate, alpha)
	if pressed {
		t.FillRoundedRect(pl, plateRadius, fade(pal.press, alpha))
	}
	edge := d2d.RectF{Left: pl.Left + 0.5, Top: pl.Top + 0.5, Right: pl.Right - 0.5, Bottom: pl.Bottom - 0.5}
	t.DrawRoundedRect(edge, plateRadius-0.5, 1, fade(pal.edge, alpha))
	if b := p.gfx.icons[i]; b != nil {
		t.DrawBitmap(b, p.g.icon(i), alpha)
	}
	t.SetTransform(sv.s, sv.x, sv.y)
	if p.keys && p.focus == i {
		t.DrawRoundedRect(p.g.ring(i), ringRadius, ringWidth, fade(pal.ring, alpha))
	}
	if p.hint == i {
		r := snap(p.g.hint(i), scroll, p.dpi)
		t.FillRoundedRect(r, hintH/2, fade(pal.hint, alpha))
		// directwrite centers the whole line, which puts the letters below the middle.
		r.Top, r.Bottom = r.Top-hintLift, r.Bottom-hintLift
		return t.DrawText(hintText, p.hintFormat, r, fade(pal.hintText, alpha))
	}
	return t.DrawText(p.names[i], p.labelFormat, lb, fade(pal.text, alpha))
}
