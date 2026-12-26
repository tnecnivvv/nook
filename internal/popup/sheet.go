package popup

import (
	"log"

	"nook/internal/d2d"
)

// sheet is one picture of all rows, with every entry at rest.
type sheet struct {
	canvas *d2d.Canvas
	area   d2d.RectF // where the picture lies in the unscrolled content, in dip
	drawn  []bool    // entries that are in the picture
}

// newSheet makes an empty picture; fillSheet draws the entries in.
func newSheet(t *d2d.Target, g grid, dpi uint32) (*sheet, error) {
	w, _ := g.size()
	pw, ph := px(w, dpi), px(float32(g.rows)*rowH, dpi)
	c, err := t.NewCanvas(uint32(pw), uint32(ph))
	if err != nil {
		return nil, err
	}
	// a whole pixel keeps the picture as sharp as the entries.
	top, scale := whole(g.slot(0).Top, dpi), float32(dpi)/96
	return &sheet{canvas: c, area: d2d.RectF{Top: top, Right: float32(pw) / scale, Bottom: top + float32(ph)/scale}, drawn: make([]bool, g.n)}, nil
}

// renewSheet starts with an empty picture, or none for an empty stack.
func (p *Popup) renewSheet() {
	p.gfx.sheet.release()
	p.gfx.sheet = nil
	if p.g.n == 0 {
		return
	}
	var err error
	if p.gfx.sheet, err = newSheet(p.gfx.panel, p.g, p.dpi); err != nil {
		log.Printf("popup picture: %v", err)
	}
}

// fillSheet draws the missing entries from to to-1 in sight into the picture.
// Note: when that fails, every frame draws the entries themselves.
func (p *Popup) fillSheet(from, to int, scroll float32, pal palette) {
	s := p.gfx.sheet
	if s == nil {
		return
	}
	var err error
	begun := false
	for i := from; i < to; i++ {
		if s.drawn[i] || !p.inSight(i, scroll) {
			continue
		}
		if !begun {
			begun = true
			s.canvas.BeginDraw()
		}
		s.canvas.SetTransform(1, 0, -s.area.Top)
		s.canvas.PushClip(p.g.slot(i))
		s.canvas.Clear(d2d.ColorF{})
		if e := p.drawEntry(s.canvas.Target, i, view{s: 1}, s.area.Top, pal, 1, false); err == nil {
			err = e
		}
		s.canvas.PopClip()
		s.drawn[i] = true
	}
	if !begun {
		return
	}
	if e := s.canvas.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		log.Printf("popup picture: %v", err)
		s.release()
		p.gfx.sheet = nil
	}
}

// draw draws the part r of the picture into t, which is scrolled already.
func (s *sheet) draw(t *d2d.Target, r d2d.RectF, alpha float32) {
	t.PushClip(r)
	t.DrawBitmap(s.canvas.Bitmap, s.area, alpha)
	t.PopClip()
}

func (s *sheet) release() {
	if s != nil {
		s.canvas.Release()
	}
}
