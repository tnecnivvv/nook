package popup

import (
	"time"

	"nook/internal/msgwin"
	"nook/internal/win"
)

// start begins opening or closing from the current open level; the message loop then calls step once per display frame.
func (p *Popup) start(s state) {
	p.st, p.at, p.from = s, time.Now(), p.e
	if s == opening {
		p.at = p.at.Add(-openLead)
	}
	if !p.animating {
		p.animating = true
		msgwin.Animate(p.step)
	}
}

// step draws one frame of the zoom and reports whether more follow; a finished closing destroys the popup.
func (p *Popup) step() bool {
	now := time.Now()
	switch p.st {
	case opening:
		p.e = openLevel(progress(p.at, now, openTime))
		if p.e >= 1 {
			p.st = open
			p.gfx.dropPicture()
		}
	case closing:
		p.e = closeLevel(progress(p.at, now, closeTime), p.from)
		if p.e <= 0 {
			p.animating = false
			p.destroy()
			return false
		}
	default:
		p.animating = false
		return false
	}
	p.redraw()
	if p.st == open {
		p.animating = false
		return false
	}
	return true
}

// redraw sets the veil and paints the panel right away, so a frame is done before the wait for the display.
func (p *Popup) redraw() {
	p.dim()
	win.InvalidateRect(p.panel)
	win.UpdateWindow(p.panel)
}
