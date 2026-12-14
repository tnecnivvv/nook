package popup

import (
	"errors"
	"log"

	"nook/internal/d2d"
	"nook/internal/target"
	"nook/internal/win"
)

// look of the entries, in dip where it is a size.
const (
	hoverScale = 1.05
	pressScale = 0.95
	ringRadius = 18
	hintText   = "Couldn't open"
	hintLift   = 0.8  // how far the capitals of the hint sit below the middle of their line
	deadAlpha  = 0.45 // opacity of the icon and the name of a dead entry
	badgeGlyph = "\uE7BA"
)

// palette holds the colors of one theme.
type palette struct {
	tint, text                  d2d.ColorF
	plateTop, plateBottom, edge d2d.ColorF
	press, ring, bar            d2d.ColorF
	field, selection            d2d.ColorF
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
		field:       d2d.ColorF{A: 0.06},
		selection:   d2d.ColorF{A: 0.14},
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
		field:       d2d.ColorF{R: 1, G: 1, B: 1, A: 0.08},
		selection:   d2d.ColorF{R: 1, G: 1, B: 1, A: 0.22},
		hint:        d2d.ColorF{A: 0.50},
		hintText:    d2d.ColorF{R: 1, G: 1, B: 1, A: 1},
	}
)

// colors of the warning sign on a dead entry, the same in both themes.
var (
	badgeFill = d2d.ColorF{R: 0.11, G: 0.11, B: 0.118, A: 0.92}
	badgeEdge = d2d.ColorF{R: 1, G: 1, B: 1, A: 0.22}
	badgeSign = d2d.ColorF{R: 1, G: 0.82, B: 0.4, A: 1}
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

// paintPanel draws the tint, the title, the entries and the scroll bar, zoomed and faded by how far the popup is open.
func (p *Popup) paintPanel() {
	var ps win.PaintStruct
	win.BeginPaint(p.panel, &ps)
	defer win.EndPaint(p.panel, &ps)
	if p.gfx == nil {
		return
	}
	pal := p.palette()
	// scrolled by whole pixels, so icons and names look the same at every offset.
	scroll := whole(p.scroll, p.dpi)
	from, to := p.g.inView(scroll)
	if p.glide != nil {
		// the first entry in sight can still be on its way into the row above.
		from = max(from-1, 0)
	}
	p.fillSheet(from, to, pal)
	t := p.gfx.panel
	alpha := float32(p.e)
	v := zoomView(p.e, p.ax, p.ay)
	t.BeginDraw()
	t.Clear(pal.tint)
	t.SetTransform(v.s, v.x, v.y)
	err := p.drawTitle(pal, alpha)
	t.PushClip(p.g.clip())
	s := p.gfx.sheet
	if s != nil && p.glide == nil {
		sv := v.shift(0, -scroll)
		t.SetTransform(sv.s, sv.x, sv.y)
		for _, r := range p.g.rest(from, to, p.live) {
			s.draw(t, r, alpha)
		}
	}
	for i := from; i < to; i++ {
		iv := v
		if p.glide != nil {
			dx, dy := p.glide.offset(p.g, i)
			iv = v.shift(whole(dx, p.dpi), whole(dy, p.dpi))
		}
		if s != nil && !p.live(i) {
			if p.glide != nil {
				sv := iv.shift(0, -scroll)
				t.SetTransform(sv.s, sv.x, sv.y)
				s.draw(t, p.g.slot(i), alpha)
			}
			continue
		}
		if e := p.drawEntry(t, i, iv, scroll, pal, alpha, true); err == nil {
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

// live reports whether entry i looks different from its picture: hovered, pressed, focused, with its menu open or with the hint.
func (p *Popup) live(i int) bool {
	return p.hover == i && (p.pressed < 0 || p.pressed == i) || p.keys && p.focus == i || p.marked == i || p.hint == i
}

// drawTitle draws the stack's name, a dimmed placeholder for a stack without one, or the field while it is renamed.
func (p *Popup) drawTitle(pal palette, alpha float32) error {
	if p.ed != nil {
		p.drawField(pal)
		return nil
	}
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

// drawEntry draws the plate, the icon and the name of entry i into t, a dead one faded with a warning sign; a live one also shows its state: a hovered plate and one with its menu open grow, a pressed one shrinks and darkens, the focus has a ring, and the hint takes the place of the name after a failed start.
func (p *Popup) drawEntry(t *d2d.Target, i int, v view, scroll float32, pal palette, alpha float32, live bool) error {
	pl, lb := p.g.plate(i), p.g.label(i)
	dead, content := p.states[i] != target.Alive, alpha
	if dead {
		content *= deadAlpha
	}
	sv := v.shift(0, -scroll)
	scale, pressed := float32(1), live && p.pressed == i && p.hover == i
	switch {
	case pressed:
		scale = pressScale
	case live && (p.hover == i || p.marked == i) && p.pressed < 0:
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
		t.DrawBitmap(b, p.g.icon(i), content)
	}
	var err error
	if dead {
		err = p.drawBadge(t, i, scroll, alpha)
	}
	t.SetTransform(sv.s, sv.x, sv.y)
	if live && p.keys && p.focus == i {
		t.DrawRoundedRect(p.g.ring(i), ringRadius, ringWidth, fade(pal.ring, alpha))
	}
	if live && p.hint == i {
		r := snap(p.g.hint(i), scroll, p.dpi)
		t.FillRoundedRect(r, hintH/2, fade(pal.hint, alpha))
		// directwrite centers the whole line, which puts the letters below the middle.
		r.Top, r.Bottom = r.Top-hintLift, r.Bottom-hintLift
		return errors.Join(err, t.DrawText(hintText, p.hintFormat, r, fade(pal.hintText, alpha)))
	}
	if s := p.gfx.sheet; live && s != nil {
		// drawn again the name could land a pixel higher or lower than in the picture.
		s.draw(t, p.g.nameSlot(i), alpha)
		return err
	}
	return errors.Join(err, t.DrawText(p.names[i], p.labelFormat, lb, fade(pal.text, content)))
}

// drawBadge draws the warning sign of a dead entry i.
func (p *Popup) drawBadge(t *d2d.Target, i int, scroll float32, alpha float32) error {
	r := snap(p.g.badge(i), scroll, p.dpi)
	radius := (r.Right - r.Left) / 2
	t.FillRoundedRect(r, radius, fade(badgeFill, alpha))
	edge := d2d.RectF{Left: r.Left + 0.5, Top: r.Top + 0.5, Right: r.Right - 0.5, Bottom: r.Bottom - 0.5}
	t.DrawRoundedRect(edge, radius-0.5, 1, fade(badgeEdge, alpha))
	return t.DrawText(badgeGlyph, p.badgeFormat, r, fade(badgeSign, alpha))
}
