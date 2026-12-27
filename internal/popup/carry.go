package popup

import (
	"log"
	"slices"
	"time"

	"nook/internal/drop"
	"nook/internal/msgwin"
	"nook/internal/win"
)

// wmPickUp tells the hidden window that a pressed entry gets dragged.
const wmPickUp = win.WmApp + 11

// leaveTime is how long an icon can be outside before the popup closes.
const leaveTime = 400 * time.Millisecond

// carryScale is how much larger the icon at the mouse is.
const carryScale = 1.15

// carry is an entry that hangs at the mouse.
type carry struct {
	a      Anchor // still needed when the popup is closed
	file   string
	entry  int       // its index in the stack, which changes only at the end
	seat   int       // the place kept free for it
	gx, gy float32   // where the mouse holds it, from the top left of its cell
	mid    win.Point // from the mouse to the middle of the icon, in pixels
	last   time.Time // when the last frame was drawn
	left   time.Time // when it went out of the panel, zero while inside
	given  bool      // let go where windows hands it to another program
}

// leaving notes whether the mouse is in the panel.
// It reports whether it has been outside for long enough to close the popup.
func (c *carry) leaving(in bool, now time.Time) bool {
	switch {
	case in:
		c.left = time.Time{}
	case c.left.IsZero():
		c.left = now
	}
	return !in && now.Sub(c.left) >= leaveTime
}

// center returns the middle of the icon for a mouse position.
func (c *carry) center(at win.Point) win.Point {
	return win.Point{X: at.X + c.mid.X, Y: at.Y + c.mid.Y}
}

// seatOf returns the place of entry i while entry held gets the place seat.
func seatOf(i, held, seat int) int {
	if i == held {
		return seat
	}
	if i > held {
		i--
	}
	if i >= seat {
		i++
	}
	return i
}

// moveTo moves element i of s to place to.
func moveTo[T any](s []T, i, to int) []T {
	v := s[i]
	return slices.Insert(slices.Delete(s, i, i+1), to, v)
}

// DragEnter lets the panel take its own entry, so no forbidden sign shows.
func (c *carry) DragEnter(files []string) bool { return true }

// DragLeave does nothing, [Popup.follow] looks where the mouse is.
func (c *carry) DragLeave() {}

// Dropped does nothing, only a panel that zooms out can still get it.
func (c *carry) Dropped(files []string) {}

// pastDrag reports whether the mouse left the spot where the button went down.
func (p *Popup) pastDrag(lParam uintptr) bool {
	dx := int32(int16(lParam&0xFFFF)) - int32(int16(p.down&0xFFFF))
	dy := int32(int16(lParam>>16&0xFFFF)) - int32(int16(p.down>>16&0xFFFF))
	return max(dx, -dx) > win.GetSystemMetricsForDpi(win.SmCxDrag, p.dpi) || max(dy, -dy) > win.GetSystemMetricsForDpi(win.SmCyDrag, p.dpi)
}

// askPickUp has the hidden window start the drag of the pressed entry.
// From the panel's own procedure the panel could not close during the drag.
func (p *Popup) askPickUp() {
	p.picked, p.pressed = p.pressed, -1
	if err := win.PostMessage(p.host, wmPickUp, 0, 0); err != nil {
		log.Printf("popup drag: %v", err)
	}
}

// pickUp drags an entry until the button is let go.
// Note: the popup can close meanwhile, also for good.
func (p *Popup) pickUp() {
	i := p.picked
	p.picked = -1
	if i < 0 || p.st != open || p.out != nil {
		return
	}
	a, seq, file := p.a, p.seq, p.a.Stack().Items[i].File
	a.StartOut()
	defer a.EndOut()
	// explorer took its time to answer, so the popup can be closed by now.
	if p.st != open || p.seq != seq || p.indexOf(file) != i || !win.LeftButtonDown() {
		return
	}
	x, y := p.point(p.down)
	y += p.scroll
	cx, cy := p.g.cell(i)
	hold, size := p.hold(i, x, y)
	mid := win.Point{X: size/2 - hold.X, Y: size/2 - hold.Y}
	c := &carry{a: a, file: file, entry: i, seat: i, gx: x - cx, gy: y - cy, mid: mid, last: time.Now()}
	path, pic, panel := a.Stack().ItemPath(i), p.picture(i, hold, size), p.panel
	p.hideTip()
	p.hover, p.tracking, p.barWide = -1, false, false
	p.carry, p.out = c, c
	if err := drop.Register(panel, c); err != nil {
		log.Printf("popup drag: %v", err)
	}
	p.following.Start(p.follow)
	win.InvalidateRect(panel)
	var r drop.Release
	var ok bool
	var err error
	msgwin.Nested(func() { r, ok, err = drop.Out(path, pic, func(r drop.Release) bool { return p.keeps(c, r) }) })
	if err != nil {
		log.Printf("popup drag %s: %v", c.file, err)
	}
	p.out = nil
	if p.carry == c {
		drop.Revoke(panel)
	}
	switch {
	case c.given:
		// it can be open again after explorer asked about a taken name.
		if p.a == a && !p.shows(c) {
			p.Close()
		}
		a.GaveOut(file, func() { p.wentOut(c) })
	case ok && !(p.shows(c) && p.inPanel(r.At)):
		a.DropOut(file, r, c.center(r.At), func() { p.wentOut(c) })
	}
	if p.shows(c) {
		p.veil.SetThrough(false)
		p.putDown(r.At, ok)
	}
	if win.RightButtonDown() {
		p.eatRight = true
		// without the panel the hidden window takes the button.
		if p.st != open {
			panel = p.host
		}
		win.SetCapture(panel)
	}
	if then := p.after; then != nil {
		p.after = nil
		then()
	}
}

// keeps reports whether nook acts on a release itself, else windows does.
func (p *Popup) keeps(c *carry, r drop.Release) bool {
	if p.shows(c) && p.inPanel(r.At) || c.a.Takes(r) {
		return true
	}
	// explorer can ask something now, meanwhile nothing follows the mouse.
	c.given = true
	c.a.StayIn()
	return false
}

// shows reports whether the panel is open and still has room for c.
func (p *Popup) shows(c *carry) bool { return p.st == open && p.carry == c }

// inPanel reports whether a screen point lies in the panel.
func (p *Popup) inPanel(at win.Point) bool {
	x, y := p.local(at)
	return x >= 0 && y >= 0 && x < p.w && y < p.h
}

// wentOut takes the entry of c out of the panel and closes the popup.
func (p *Popup) wentOut(c *carry) {
	if p.shows(c) {
		p.dropEntry(c.entry)
		p.Close()
	}
}

// StopDrag cancels a running drag and calls then once it is over.
// It reports false without a drag, also for a nil popup.
func (p *Popup) StopDrag(then func()) bool {
	if p == nil || p.out == nil {
		return false
	}
	p.after = then
	drop.Cancel()
	return true
}

// hold returns where the mouse holds the icon of entry i, and its edge.
// x and y are a content point in dip, the results are pixels.
func (p *Popup) hold(i int, x, y float32) (at win.Point, size int32) {
	size = px(iconSize*carryScale, p.dpi)
	r := p.g.icon(i)
	in := func(v float32) int32 { return max(0, min(px(v*carryScale, p.dpi), size-1)) }
	return win.Point{X: in(x - r.Left), Y: in(y - r.Top)}, size
}

// picture is the icon of entry i for the mouse, nil while it still loads.
func (p *Popup) picture(i int, hold win.Point, size int32) *drop.Picture {
	s := p.a.Stack()
	img := p.icons.get(iconKey{stack: s.ID, file: s.Items[i].File, size: p.iconSize})
	if img == nil {
		return nil
	}
	return drop.NewPicture(img, int(size), hold)
}

// local turns a screen point into dip in the panel.
func (p *Popup) local(at win.Point) (x, y float32) {
	s := float32(p.dpi) / 96
	return float32(at.X-p.x) / s, float32(at.Y-p.y) / s
}

// follow makes room for the dragged entry or shows its place on the desktop.
// It runs once per frame, also after the popup closed.
func (p *Popup) follow() bool {
	c := p.out
	if c == nil || c.given {
		return false
	}
	now := time.Now()
	passed := now.Sub(c.last)
	c.last = now
	at, err := win.GetCursorPos()
	if err != nil {
		return true
	}
	if !p.shows(c) {
		// another program can have the keyboard by now.
		if win.EscapeDown() {
			drop.Cancel()
		}
		c.a.MoveOut(at, c.center(at))
		return true
	}
	in := p.inPanel(at)
	p.veil.SetThrough(!in)
	// outside the others close the gap.
	seat := p.g.n - 1
	if in {
		c.a.StayIn()
		x, y := p.local(at)
		p.setScroll(edgeScroll(p.g, p.scroll, y, passed))
		seat = p.g.seat(x, y, p.scroll)
	} else {
		c.a.MoveOut(at, c.center(at))
	}
	if seat != c.seat {
		from := p.spots()
		c.seat = seat
		p.glideFrom(from)
	}
	if c.leaving(in, now) {
		p.zoomOut()
	}
	return true
}

// putDown ends the carry and keeps the new order if the button was let go.
// The entry glides from the mouse into its place.
func (p *Popup) putDown(at win.Point, ok bool) {
	c := p.carry
	if !ok {
		var err error
		if at, err = win.GetCursorPos(); err != nil {
			log.Printf("popup drag: %v", err)
		}
	}
	x, y := p.local(at)
	from, to := p.spots(), c.entry
	from[c.entry] = spot{x - c.gx, y - c.gy + p.scroll}
	if ok && p.inPanel(at) {
		to = p.g.seat(x, y, p.scroll)
	}
	p.carry = nil
	if to != c.entry && p.indexOf(c.file) == c.entry {
		if err := p.a.Stack().Move(c.entry, to); err != nil {
			log.Printf("popup order: %v", err)
		} else {
			p.moveEntry(c.entry, to)
			from = moveTo(from, c.entry, to)
			p.a.Refresh()
		}
	}
	p.glideFrom(from)
}

// moveEntry moves entry i of the panel to place to, like in the stack.
func (p *Popup) moveEntry(i, to int) {
	p.hideHint()
	p.names = moveTo(p.names, i, to)
	p.lines = moveTo(p.lines, i, to)
	p.cut = moveTo(p.cut, i, to)
	p.states = moveTo(p.states, i, to)
	p.gfx.icons = moveTo(p.gfx.icons, i, to)
	if p.focus >= 0 {
		p.focus = seatOf(p.focus, i, to)
	}
	p.renewSheet()
}
