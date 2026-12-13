package popup

import (
	"math"
	"slices"

	"nook/internal/glassmenu"
	"nook/internal/stack"
	"nook/internal/win"
)

// contextMenu opens the menu of the entry under a screen point packed in lParam, or of the focused one for the menu key and shift+f10; the title and the space between the entries have none.
func (p *Popup) contextMenu(lParam uintptr) {
	if p.st != open || p.dragging || p.pressed >= 0 {
		return
	}
	// windows sends -1, -1 instead of a point when a key asked for the menu.
	keyboard := uint32(lParam) == math.MaxUint32
	i, at := -1, win.Point{X: int32(int16(lParam & 0xFFFF)), Y: int32(int16(lParam >> 16 & 0xFFFF))}
	switch {
	case !keyboard:
		s := float32(p.dpi) / 96
		i = p.g.at(float32(at.X-p.x)/s, float32(at.Y-p.y)/s, p.scroll)
	case p.keys && p.ed == nil:
		i = p.focus
	}
	if i < 0 {
		return
	}
	if keyboard {
		p.setScroll(reveal(p.g, p.scroll, i))
		pl := p.g.plate(i)
		at = win.Point{X: p.x + px((pl.Left+pl.Right)/2, p.dpi), Y: p.y + px((pl.Top+pl.Bottom)/2-p.scroll, p.dpi)}
	}
	p.finishEdit(true)
	p.hideHint()
	p.hideTip()
	p.closeMenu()
	seq, file := p.seq, p.a.Stack().Items[i].File
	p.menu = glassmenu.New(p.instance, "", glassmenu.Item{Glyph: "", Text: "Remove from stack", Run: func() { p.remove(seq, file) }})
	p.menu.Attach(p.panel, p.deactivated)
	p.marked = i
	p.menu.Open(at, keyboard)
	if !p.menu.IsOpen() {
		p.marked = -1
	}
	win.InvalidateRect(p.panel)
}

// closeMenu closes the menu of an entry if one is open.
func (p *Popup) closeMenu() {
	if p.menu != nil {
		p.menu.Close()
	}
	p.marked = -1
}

// clickBeside closes the menu when one is open, else the popup.
func (p *Popup) clickBeside() {
	if p.menu.IsOpen() {
		p.menu.Cancel()
		return
	}
	p.Close()
}

// remove puts a shortcut back where it came from; it does nothing once the popup its menu belongs to, opening seq, is closing or closed.
func (p *Popup) remove(seq int, file string) {
	if p.st != open || p.seq != seq {
		return
	}
	if i := p.indexOf(file); i >= 0 {
		p.a.Remove(i, func() { p.dropEntry(i) })
	}
}

// indexOf returns the entry of a shortcut in the open stack, or -1 when it is no longer there.
func (p *Popup) indexOf(file string) int {
	return slices.IndexFunc(p.a.Stack().Items, func(it stack.Item) bool { return it.File == file })
}
