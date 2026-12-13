package popup

import (
	"log"

	"nook/internal/d2d"
)

// sheet is one picture of all rows below each other, with every entry as it looks without hover, press, focus, menu and hint; scrolling moves it and the zoom scales it.
type sheet struct {
	canvas *d2d.Canvas
	area   d2d.RectF // where the picture lies in the unscrolled content, in dip
	drawn  []bool    // entries that are in the picture
}

// newSheet makes an empty picture for the entries of g at dpi; fillSheet draws them in when they come into sight.
func newSheet(t *d2d.Target, g grid, dpi uint32) (*sheet, error) {
	w, _ := g.size()
	pw, ph := px(w, dpi), px(float32(g.rows)*rowH, dpi)
	c, err := t.NewCanvas(uint32(pw), uint32(ph))
	if err != nil {
		return nil, err
	}
	// begins on a whole pixel, so the picture is as sharp as the entries drawn by themselves.
	top, scale := whole(g.slot(0).Top, dpi), float32(dpi)/96
	return &sheet{canvas: c, area: d2d.RectF{Top: top, Right: float32(pw) / scale, Bottom: top + float32(ph)/scale}, drawn: make([]bool, g.n)}, nil
}

// renewSheet starts with an empty picture, at first and after the entries got new places.
func (p *Popup) renewSheet() {
	p.gfx.sheet.release()
	var err error
	if p.gfx.sheet, err = newSheet(p.gfx.panel, p.g, p.dpi); err != nil {
		log.Printf("popup picture: %v", err)
	}
}

// fillSheet draws the entries from to to-1 into the picture that are missing there; when that fails the picture is given up and every frame draws the entries themselves.
func (p *Popup) fillSheet(from, to int, pal palette) {
	s := p.gfx.sheet
	if s == nil {
		return
	}
	var err error
	begun := false
	for i := from; i < to; i++ {
		if s.drawn[i] {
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

// draw draws the part r of the picture into t, whose transform is the one of the scrolled content.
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
