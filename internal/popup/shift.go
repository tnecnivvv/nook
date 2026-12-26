package popup

import (
	"slices"
	"time"

	"nook/internal/win"
)

// glideTime is how long the entries take into their new places.
const glideTime = 150 * time.Millisecond

// spot is the top left of an entry in the unscrolled content, in dip.
type spot struct{ x, y float32 }

// glide moves the entries from where they were seen into their places.
type glide struct {
	from []spot
	at   time.Time // when the first frame was drawn
	p    float64   // progress, 0 to 1
}

// step advances the glide to now and reports whether it goes on.
// The clock starts with the first step, nook can wait for explorer before it.
func (m *glide) step(now time.Time) bool {
	if m.at.IsZero() {
		m.at = now
	}
	m.p = progress(m.at, now, glideTime)
	return m.p < 1
}

// spot returns where entry i is seen on its way to the place to.
func (m *glide) spot(i int, to spot) spot {
	left := float32(1 - openLevel(m.p))
	return spot{to.x + (m.from[i].x-to.x)*left, to.y + (m.from[i].y-to.y)*left}
}

// spot returns where entry i is seen now.
func (p *Popup) spot(i int) spot {
	at := i
	if p.carry != nil {
		at = seatOf(i, p.carry.entry, p.carry.seat)
	}
	x, y := p.g.cell(at)
	if p.glide != nil {
		return p.glide.spot(i, spot{x, y})
	}
	return spot{x, y}
}

// spots returns where all entries are seen now.
func (p *Popup) spots() []spot {
	all := make([]spot, p.g.n)
	for i := range all {
		all[i] = p.spot(i)
	}
	return all
}

// glideFrom moves the entries from the given spots into their places.
func (p *Popup) glideFrom(from []spot) {
	p.glide = nil
	if p.animate {
		p.glide = &glide{from: from}
		p.run()
	}
	win.InvalidateRect(p.panel)
}

// focusAfter returns the entry that has the keyboard focus after entry gone was removed and n are left: the same one, or the one that moved into the place of the removed one.
func focusAfter(focus, gone, n int) int {
	if focus > gone {
		focus--
	}
	return min(focus, n-1)
}

// dropEntry takes entry i out of the panel, which keeps its size and columns until it closes, and lets the others glide together; with no shortcut left in the stack it closes the popup.
func (p *Popup) dropEntry(i int) {
	s := p.a.Stack()
	if len(s.Items) == 0 {
		p.Close()
		return
	}
	p.hideHint()
	p.hideTip()
	from := slices.Delete(p.spots(), i, i+1)
	p.carry = nil
	p.names = slices.Delete(p.names, i, i+1)
	p.lines = slices.Delete(p.lines, i, i+1)
	p.cut = slices.Delete(p.cut, i, i+1)
	p.states = slices.Delete(p.states, i, i+1)
	p.gfx.icons[i].Release()
	p.gfx.icons = slices.Delete(p.gfx.icons, i, i+1)
	p.icons.prune(s, p.iconSize)
	p.g = p.g.without()
	before := p.scroll
	p.scroll = clampScroll(p.scroll, p.g.maxScroll())
	focused := p.keys && p.focus == i
	p.focus = focusAfter(p.focus, i, p.g.n)
	if focused {
		p.scroll = reveal(p.g, p.scroll, p.focus)
	}
	p.renewSheet()
	p.hover, p.pressed, p.marked = -1, -1, -1
	if p.tracking {
		p.hover = p.hit(p.mouse)
		p.hoverChanged()
	}
	for j := range from {
		from[j].y += p.scroll - before
	}
	p.glideFrom(from)
}
