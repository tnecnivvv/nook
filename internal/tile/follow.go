package tile

import (
	"log"
	"slices"
	"strings"

	"nook/internal/stack"
	"nook/internal/win"
)

// startMargin is how far in pixels the mouse can be off the icon at the start.
const startMargin = 8

// dragIcon is a shortcut on the desktop that can become a stack.
type dragIcon struct {
	path string
	rect win.Rect // its image in screen pixels
	mon  monitor
}

// drag follows a drag and drop of explorer over the desktop icons.
type drag struct {
	m     *Manager
	icons []dragIcon
	files []string  // the dragged files, at first only the icon under the mouse
	taken bool      // windows gave the files and they can go into a stack
	off   bool      // something else is dragged, explorer handles it alone
	ended bool      // the mouse button is up, only the drop can still come
	over  *dragIcon // the icon under the glass, or nil
	drop  []string  // what becomes a stack, set by the drop
	glass *overlay
}

// startDrag begins to follow a drag with the left mouse button.
// Note: right after a change on the desktop explorer handles it alone.
// Note: a shortcut renamed since the last read of the icons is no target.
func (m *Manager) startDrag() {
	m.endDrag()
	if m.stale || m.fetch != nil || !win.LeftButtonDown() {
		return
	}
	mons, err := monitors()
	if err != nil {
		log.Printf("drag monitors: %v", err)
		return
	}
	icons := dragIcons(m.lay, mons, func(path string) bool { return stack.Accepts([]string{path}) })
	p, err := win.GetCursorPos()
	if err != nil || len(icons) == 0 {
		return
	}
	d := &drag{m: m, icons: icons}
	if ic := iconAt(icons, p, startMargin); ic != nil {
		d.files = []string{ic.path}
	}
	if d.glass, err = newOverlay(d); err != nil {
		log.Printf("drag overlay: %v", err)
		return
	}
	m.drag = d
}

// endDrag stops following and frees the glass, also without a drag.
func (m *Manager) endDrag() {
	if m.drag != nil {
		m.drag.glass.destroy()
		m.drag = nil
	}
}

// running reports whether the mouse button is still down, false on nil.
func (d *drag) running() bool { return d != nil && !d.ended }

// release waits a moment for the drop, which can come after the button is up.
// It does nothing on nil.
func (d *drag) release() {
	if d.running() {
		d.ended = true
		d.glass.stopFollowing()
	}
}

// iconsLoaded hands loaded icons to the glass; it does nothing on nil.
func (d *drag) iconsLoaded() {
	if d != nil {
		d.glass.iconsLoaded()
	}
}

// step puts the glass over the shortcut under the mouse.
func (d *drag) step() {
	if !win.LeftButtonDown() {
		d.release()
		return
	}
	p, err := win.GetCursorPos()
	if err != nil || d.off {
		return
	}
	var ic *dragIcon
	// any other window there covers the desktop.
	if w := win.WindowFromPoint(p); w == d.m.listView || w == d.glass.hwnd {
		if d.over != nil && contains(d.glass.rect, p) {
			return
		}
		ic = iconAt(d.icons, p, 0)
	}
	if ic != nil && hasPath(d.files, ic.path) {
		ic = nil
	}
	if ic == d.over {
		return
	}
	d.hide()
	if ic == nil {
		return
	}
	d.over = ic
	d.glass.place(ic)
	// from icon to icon windows sees the same window and asks only once.
	if d.taken {
		d.glass.fadeIn(ic.path)
	}
}

func (d *drag) hide() {
	if d.over != nil {
		d.over = nil
		d.glass.hide()
	}
}

// DragEnter takes the files when they and the icon can become a stack.
func (d *drag) DragEnter(files []string) bool {
	if d.over == nil {
		return false
	}
	d.files = files
	if !stack.Accepts(files) {
		d.off = true
		d.hide()
		return false
	}
	d.taken = true
	if hasPath(files, d.over.path) {
		d.hide()
		return false
	}
	d.glass.fadeIn(d.over.path)
	return true
}

// DragLeave takes the glass away.
func (d *drag) DragLeave() { d.hide() }

// Dropped keeps the files for a message, explorer waits for the return.
func (d *drag) Dropped(files []string) {
	if d.over == nil {
		return
	}
	d.drop = append([]string{d.over.path}, files...)
	d.release()
	if err := win.PostMessage(d.glass.hwnd, wmDropped, 0, 0); err != nil {
		log.Printf("drag drop: %v", err)
		d.drop = nil
	}
}

// create makes the stack after a drop and ends the drag.
func (d *drag) create() {
	if d.drop != nil && d.over != nil {
		d.m.stackOnIcon(*d.over, d.drop)
	}
	d.m.endDrag()
}

// dragIcons returns the desktop icons that can become a stack.
func dragIcons(lay layout, mons []monitor, ok func(path string) bool) []dragIcon {
	var out []dragIcon
	for i, path := range lay.names {
		c := lay.icons[i]
		k := slices.IndexFunc(mons, func(m monitor) bool { return contains(m.work, c) })
		if path == "" || k < 0 || !ok(path) {
			continue
		}
		size := px(lay.icon, mons[k].dpi)
		x, y := c.X-size/2, c.Y-size/2
		out = append(out, dragIcon{path: path, rect: win.Rect{Left: x, Top: y, Right: x + size, Bottom: y + size}, mon: mons[k]})
	}
	return out
}

// iconAt returns the icon whose image, larger by more on every side, holds p.
func iconAt(icons []dragIcon, p win.Point, more int32) *dragIcon {
	for i := range icons {
		r := icons[i].rect
		if contains(win.Rect{Left: r.Left - more, Top: r.Top - more, Right: r.Right + more, Bottom: r.Bottom + more}, p) {
			return &icons[i]
		}
	}
	return nil
}

func contains(r win.Rect, p win.Point) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

// hasPath reports whether path is one of files, ignoring case like windows.
func hasPath(files []string, path string) bool {
	return slices.ContainsFunc(files, func(f string) bool { return strings.EqualFold(f, path) })
}
