package popup

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// scrimDim is the black laid over the veil's acrylic when the popup is fully open.
const scrimDim = 0.22

// palette holds the colors of one theme.
type palette struct {
	tint, text                  d2d.ColorF
	plateTop, plateBottom, edge d2d.ColorF
}

var (
	lightPalette = palette{
		tint:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.30},
		text:        d2d.ColorF{A: 0.89},
		plateTop:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.55},
		plateBottom: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.30},
		edge:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.35},
	}
	darkPalette = palette{
		tint:        d2d.ColorF{A: 0.20},
		text:        d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
		plateTop:    d2d.ColorF{R: 1, G: 1, B: 1, A: 0.14},
		plateBottom: d2d.ColorF{R: 1, G: 1, B: 1, A: 0.06},
		edge:        d2d.ColorF{R: 1, G: 1, B: 1, A: 0.18},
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

// paintScrim lays the black over the veil's acrylic, as dark as the popup is open.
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

// paintPanel draws the tint, the title and the entries, zoomed and faded by how far the popup is open.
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
	t.PushClip(p.g.content())
	for i := range p.names {
		if e := p.drawEntry(i, v, pal, alpha); err == nil {
			err = e
		}
	}
	t.PopClip()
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

// drawEntry draws the plate, the icon and the name of entry i, skipping entries scrolled out of sight.
func (p *Popup) drawEntry(i int, v view, pal palette, alpha float32) error {
	t := p.gfx.panel
	pl, lb := p.g.plate(i), p.g.label(i)
	c := p.g.content()
	if lb.Bottom-p.scroll < c.Top || pl.Top-p.scroll > c.Bottom {
		return nil
	}
	sv := v.shift(0, -p.scroll)
	t.SetTransform(sv.s, sv.x, sv.y)
	t.FillRoundedRectGradient(pl, plateRadius, p.gfx.plate, alpha)
	edge := d2d.RectF{Left: pl.Left + 0.5, Top: pl.Top + 0.5, Right: pl.Right - 0.5, Bottom: pl.Bottom - 0.5}
	t.DrawRoundedRect(edge, plateRadius-0.5, 1, fade(pal.edge, alpha))
	if b := p.gfx.icons[i]; b != nil {
		t.DrawBitmap(b, p.g.icon(i), alpha)
	}
	return t.DrawText(p.names[i], p.labelFormat, lb, fade(pal.text, alpha))
}
