package tile

import (
	"log"
	"slices"

	"golang.org/x/sys/windows"

	"nook/internal/desktop"
	"nook/internal/drop"
	"nook/internal/stack"
	"nook/internal/win"
)

// out is a shortcut on its way out of a popup.
type out struct {
	from    *Tile
	frame   *cellFrame // nil when windows refused it
	center  win.Point  // the icon center the cell below belongs to
	at      win.Point  // top left of the free cell nearest to center
	size    int32
	ok      bool       // there is such a cell
	folders []dragIcon // desktop icons that explorer drops on
}

// onFolder reports whether explorer drops on an icon at p, false on nil.
func (o *out) onFolder(p win.Point) bool { return o != nil && iconAt(o.folders, p, 0) != nil }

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
	m.endDrag()
	// with old icons nothing on the desktop is a target.
	if m.stale {
		return
	}
	o.folders = folderIcons(m.lay, mons, m.labelH, isFolder)
	// while windows asks for admin rights no stack is made.
	if m.fetch != nil {
		return
	}
	if m.drag = m.newDrag(mons); m.drag != nil {
		m.drag.taken = true
	}
}

// MoveOut shows the cell the shortcut would get, or the glass on an icon.
// center is the middle of the icon at the mouse.
func (t *Tile) MoveOut(mouse, center win.Point) {
	m, o := t.m, t.m.out
	if o == nil {
		return
	}
	hwnd := win.WindowFromPoint(mouse)
	if m.drag != nil {
		m.drag.follow(hwnd, mouse)
	}
	if !m.freeAt(hwnd, mouse) {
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

// StayIn hides frame and glass while the shortcut is over its popup.
func (t *Tile) StayIn() {
	if t.m.out != nil {
		t.m.out.frame.hide()
	}
	if t.m.drag != nil {
		t.m.drag.hide()
	}
}

// Takes reports whether [Tile.DropOut] acts on a release, also by doing nothing.
// Folders, the recycle bin and other programs are left to windows.
func (t *Tile) Takes(r drop.Release) bool {
	m := t.m
	switch {
	case tiles[r.Window] != nil, m.drag != nil && r.Window == m.drag.glass.hwnd:
		return true
	case r.Window == m.listView:
		return !m.out.onFolder(r.At)
	}
	return false
}

// DropOut moves a shortcut to a free spot on the desktop or into another stack.
// On a desktop icon both become a new stack; elsewhere the shortcut stays.
// taken runs like in [Tile.Remove], but only when the shortcut left.
func (t *Tile) DropOut(file string, r drop.Release, center win.Point, taken func()) {
	i := slices.IndexFunc(t.stack.Items, func(it stack.Item) bool { return it.File == file })
	if i < 0 || t.hwnd == 0 {
		return
	}
	if to := tiles[r.Window]; to != nil {
		if to.takes(nil) {
			t.giveTo(to, i, taken)
		}
		return
	}
	// looked up again, the button can be up before the glass is there.
	if t.m.drag != nil {
		if ic := t.m.drag.under(r.Window, r.At); ic != nil {
			t.joinIcon(*ic, file, taken)
			return
		}
	}
	if !t.m.freeAt(r.Window, r.At) {
		return
	}
	b, err := t.stack.ToDesktop(i)
	if err != nil {
		log.Printf("tile %s drag out: %v", t.stack.ID, err)
	}
	if b.Path == "" {
		t.m.notify(file + staysText)
		return
	}
	t.left(file, []stack.Back{b}, &center, taken)
}

// giveTo moves shortcut i to the end of the stack of another tile.
func (t *Tile) giveTo(to *Tile, i int, taken func()) {
	file := t.stack.Items[i].File
	b, err := t.stack.Transfer(i, to.stack)
	if err != nil {
		log.Printf("tile %s to %s: %v", t.stack.ID, to.stack.ID, err)
	}
	if b.Path == "" {
		t.m.notify(file + staysText)
		return
	}
	to.Refresh()
	to.Check()
	t.left(file, []stack.Back{b}, nil, taken)
}

// joinIcon makes a stack of a desktop icon and a shortcut of t, in its cell.
func (t *Tile) joinIcon(ic dragIcon, file string, taken func()) {
	m := t.m
	s := m.emptyStack()
	if s == nil {
		return
	}
	paths := []string{ic.path}
	// the answer comes later, an open popup would still show the shortcut.
	if stack.NeedsFetch(paths) {
		m.events.Close()
	}
	m.fetchFor(t, s, paths, func(got stack.Fetched) { t.fillWith(s, ic, file, got, taken) })
}

// fillWith moves the icon and the shortcut into the new stack s.
// When the admin question was declined both stay, without a message.
func (t *Tile) fillWith(s *stack.Stack, ic dragIcon, file string, got stack.Fetched, taken func()) {
	added, b, err := s.FillFrom(ic.path, t.stack, file, got)
	if err != nil {
		log.Printf("tile %s to a new stack: %v", t.stack.ID, err)
	}
	if b.Path == "" && err != nil {
		t.m.notify(noStackText + "\n" + file + staysText)
	}
	if len(added) > 0 {
		t.m.showFilled(s, ic, added)
	}
	if b.Path != "" {
		t.left(file, []stack.Back{b}, nil, taken)
	}
}

// EndOut takes frame and glass away after the drag.
func (t *Tile) EndOut() { t.m.endOut() }

func (m *Manager) endOut() {
	if m.out != nil {
		m.out.frame.destroy()
		m.out = nil
		m.endDrag()
	}
}

// freeAt reports whether the bare desktop is at p, without an icon.
// hwnd is the window there.
func (m *Manager) freeAt(hwnd uintptr, p win.Point) bool {
	if m.listView == 0 || hwnd != m.listView || m.out.onFolder(p) {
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

// isFolder reports whether a desktop icon is a folder or, without a path,
// something like the recycle bin.
func isFolder(path string) bool {
	if path == "" {
		return true
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(p)
	return err == nil && attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0
}

// folderIcons returns the icons that are ok with the first line of their name,
// as wide as the image; labelH is the height of two lines in dip.
func folderIcons(lay layout, mons []monitor, labelH float64, ok func(path string) bool) []dragIcon {
	out := dragIcons(lay, mons, ok)
	for i := range out {
		out[i].rect.Bottom += px(labelGap+labelH/2, out[i].mon.dpi)
	}
	return out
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
