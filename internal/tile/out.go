package tile

import (
	"log"
	"slices"

	"nook/internal/desktop"
	"nook/internal/drop"
	"nook/internal/stack"
	"nook/internal/win"
)

// out is a shortcut on its way out of a popup.
type out struct {
	from   *Tile
	frame  *cellFrame // nil when windows refused it
	center win.Point  // the icon center the cell below belongs to
	at     win.Point  // top left of the free cell nearest to center
	size   int32
	ok     bool // there is such a cell
}

// StartOut gets ready for a shortcut that is dragged out of the popup.
// Explorer is asked for its icons now, not during the drag.
func (t *Tile) StartOut() {
	m := t.m
	m.endOut()
	mons, err := monitors()
	if err != nil {
		log.Printf("drag out monitors: %v", err)
		return
	}
	// readIcons logs its errors and keeps the last grid.
	_ = m.readIcons(primary(mons))
	// nook can quit while explorer answers.
	if m.factory == nil {
		return
	}
	o := &out{from: t}
	if o.frame, err = newCellFrame(m); err != nil {
		log.Printf("drag out frame: %v", err)
	}
	m.out = o
}

// MoveOut shows the cell the shortcut would get, or none.
// center is the middle of the icon at the mouse.
func (t *Tile) MoveOut(mouse, center win.Point) {
	m, o := t.m, t.m.out
	if o == nil {
		return
	}
	if !m.freeAt(win.WindowFromPoint(mouse), mouse) {
		o.frame.hide()
		return
	}
	if o.size == 0 || o.center != center {
		o.center = center
		o.at, o.size, o.ok = m.freeCell(center)
	}
	if !o.ok {
		o.frame.hide()
		return
	}
	o.frame.show(o.at, o.size)
}

// StayIn hides the frame while the shortcut is over its popup.
func (t *Tile) StayIn() {
	if t.m.out != nil {
		t.m.out.frame.hide()
	}
}

// DropOut moves a shortcut to a free spot on the desktop or into another stack.
// It reports whether the shortcut left; taken runs like in [Tile.Remove].
func (t *Tile) DropOut(file string, r drop.Release, center win.Point, taken func()) bool {
	i := slices.IndexFunc(t.stack.Items, func(it stack.Item) bool { return it.File == file })
	if i < 0 || t.hwnd == 0 {
		return false
	}
	if to := tiles[r.Window]; to != nil {
		return to.takes(nil) && t.giveTo(to, i, taken)
	}
	if !t.m.freeAt(r.Window, r.At) {
		return false
	}
	b, err := t.stack.ToDesktop(i)
	if err != nil {
		log.Printf("tile %s drag out: %v", t.stack.ID, err)
	}
	if b.Path == "" {
		t.m.notify(file + staysText)
		return false
	}
	t.left(file, []stack.Back{b}, &center, taken)
	return true
}

// giveTo moves shortcut i to the end of the stack of another tile.
func (t *Tile) giveTo(to *Tile, i int, taken func()) bool {
	file := t.stack.Items[i].File
	b, err := t.stack.Transfer(i, to.stack)
	if err != nil {
		log.Printf("tile %s to %s: %v", t.stack.ID, to.stack.ID, err)
	}
	if b.Path == "" {
		t.m.notify(file + staysText)
		return false
	}
	to.Refresh()
	to.Check()
	t.left(file, []stack.Back{b}, nil, taken)
	return true
}

// EndOut takes the frame away after the drag.
func (t *Tile) EndOut() { t.m.endOut() }

func (m *Manager) endOut() {
	if m.out != nil {
		m.out.frame.destroy()
		m.out = nil
	}
}

// freeAt reports whether the bare desktop is at p, without an icon.
// hwnd is the window there.
func (m *Manager) freeAt(hwnd uintptr, p win.Point) bool {
	if m.listView == 0 || hwnd != m.listView {
		return false
	}
	mon, err := monitorAt(p)
	if err != nil {
		log.Printf("drag out monitor: %v", err)
		return false
	}
	return !onIcon(p, m.lay.icons, px(m.lay.icon, mon.dpi))
}

// onIcon reports whether p lies on the image of an icon, size pixels wide.
func onIcon(p win.Point, icons []win.Point, size int32) bool {
	return slices.ContainsFunc(icons, func(c win.Point) bool {
		x, y := c.X-size/2, c.Y-size/2
		return contains(win.Rect{Left: x, Top: y, Right: x + size, Bottom: y + size}, p)
	})
}

// freeCell returns top left and edge of the free cell nearest to c.
// With auto arrange explorer picks the place, so there is none.
func (m *Manager) freeCell(c win.Point) (at win.Point, size int32, ok bool) {
	mon, err := monitorAt(c)
	if err != nil {
		log.Printf("drag out monitor: %v", err)
		return at, 0, false
	}
	r := rasterOf(mon, m.lay)
	if m.lay.guessed || m.lay.arrange&desktop.AutoArrange != 0 {
		return at, r.size, false
	}
	at, _, ok = r.nearest(c, r.used(m.lay.icons, m.centers(nil)))
	return at, r.size, ok
}
