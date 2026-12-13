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
	p.run()
}

// run lets the message loop call step once per display frame until nothing moves any more.
func (p *Popup) run() {
	if !p.animating {
		p.animating = true
		msgwin.Animate(p.step)
	}
}

// step draws one frame of the zoom or of the entries gliding together and reports whether more follow; a finished closing destroys the popup.
func (p *Popup) step() bool {
	now := time.Now()
	gliding := p.glide != nil
	if gliding && !p.glide.step(now) {
		p.glide = nil
	}
	switch p.st {
	case open:
		if gliding {
			win.InvalidateRect(p.panel)
			win.UpdateWindow(p.panel)
		}
		p.animating = p.glide != nil
		return p.animating
	case opening:
		p.e = openLevel(progress(p.at, now, openTime))
		if p.e >= 1 {
			p.st = open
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
	p.veil.SetLevel(p.e)
	win.InvalidateRect(p.panel)
	win.UpdateWindow(p.panel)
}
