package popup

import (
	"slices"
	"time"

	"nook/internal/win"
)

// glideTime is how long the entries take into their new places after one was removed.
const glideTime = 150 * time.Millisecond

// glide moves the entries from the places they had before one was removed into the ones they have now.
type glide struct {
	gone     int       // index of the removed entry
	scrolled float32   // how far the content was scrolled back because a row went away, in dip
	at       time.Time // when the first frame was drawn
	p        float64   // progress, 0 to 1
}

// step advances the glide to now and reports whether it goes on; the clock starts with the first step, because nook waits for explorer right after a removal.
func (m *glide) step(now time.Time) bool {
	if m.at.IsZero() {
		m.at = now
	}
	m.p = progress(m.at, now, glideTime)
	return m.p < 1
}

// offset returns how far entry i of the grid without the removed entry still is from its place, in dip.
func (m *glide) offset(g grid, i int) (dx, dy float32) {
	was := i
	if i >= m.gone {
		was++
	}
	x, y := g.cell(i)
	ox, oy := g.cell(was)
	left := float32(1 - openLevel(m.p))
	return (ox - x) * left, (oy - y - m.scrolled) * left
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
	if p.animate {
		p.glide = &glide{gone: i, scrolled: before - p.scroll}
		p.run()
	}
	win.InvalidateRect(p.panel)
}
