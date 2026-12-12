package popup

import "nook/internal/d2d"

// scrolling in dip: half a row per wheel notch, and the scroll bar at the right edge of the content.
const (
	wheelStep = rowH / 2
	wheelUnit = 120 // WHEEL_DELTA, one notch of a mouse wheel
	barInset  = 4
	barThin   = 2
	barWide   = 6 // while the mouse is over the bar
	barHit    = 14
	barMin    = 24
)

// wheel returns the scroll offset after a wheel turn of delta, where a positive delta turns away from the user and scrolls up.
func wheel(scroll float32, delta int16, maxScroll float32) float32 {
	return clampScroll(scroll-float32(delta)/wheelUnit*wheelStep, maxScroll)
}

func clampScroll(scroll, maxScroll float32) float32 {
	return max(0, min(scroll, maxScroll))
}

// reveal returns the scroll offset that shows the whole row of entry i and moves as little as possible.
func reveal(g grid, scroll float32, i int) float32 {
	top := float32(i/g.cols) * rowH
	view := float32(g.shown) * rowH
	switch {
	case top < scroll:
		scroll = top
	case top+rowH > scroll+view:
		scroll = top + rowH - view
	}
	return clampScroll(scroll, g.maxScroll())
}

// bar returns the scroll bar's track and thumb in dip, thin or wide; ok is false when nothing scrolls.
func bar(g grid, scroll float32, wide bool) (track, thumb d2d.RectF, ok bool) {
	m := g.maxScroll()
	if m <= 0 {
		return d2d.RectF{}, d2d.RectF{}, false
	}
	c := g.content()
	width := float32(barThin)
	if wide {
		width = barWide
	}
	track = d2d.RectF{Left: c.Right - barInset - width, Top: c.Top, Right: c.Right - barInset, Bottom: c.Bottom}
	length := track.Bottom - track.Top
	size := max(barMin, length*(length/(length+m)))
	top := track.Top + (length-size)*scroll/m
	thumb = d2d.RectF{Left: track.Left, Top: top, Right: track.Right, Bottom: top + size}
	return track, thumb, true
}

// onBar reports whether a panel point in dip is close enough to the scroll bar to widen it and to grab its thumb.
func onBar(g grid, x, y float32) bool {
	c := g.content()
	return g.maxScroll() > 0 && x >= c.Right-barHit && x < c.Right && y >= c.Top && y < c.Bottom
}

// drag returns the scroll offset after the thumb moved dy dip from where it was grabbed at offset from.
func drag(g grid, from, dy float32) float32 {
	track, thumb, ok := bar(g, from, false)
	if !ok {
		return 0
	}
	room := (track.Bottom - track.Top) - (thumb.Bottom - thumb.Top)
	if room <= 0 {
		return from
	}
	return clampScroll(from+dy*g.maxScroll()/room, g.maxScroll())
}
