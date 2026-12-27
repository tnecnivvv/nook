package popup

import (
	"fmt"
	"math"
	"slices"

	"nook/internal/dialog"
	"nook/internal/glassmenu"
	"nook/internal/stack"
	"nook/internal/target"
	"nook/internal/win"
)

// contextMenu opens the menu of the entry under a screen point packed in lParam, or of the focused one for the menu key and shift+f10; the title and the space between the entries have none.
func (p *Popup) contextMenu(lParam uintptr) {
	if p.st != open || p.dragging || p.pressed >= 0 || p.carry != nil {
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
	items := []glassmenu.Item{{Glyph: "", Text: "Remove from stack", Run: func() { p.remove(seq, file) }}}
	if p.states[i] != target.Alive {
		items = append(items, glassmenu.Item{Glyph: "\uE74D", Text: "Delete", Run: func() { p.askDelete(seq, file) }})
	}
	p.menu = glassmenu.New(p.instance, "", items...)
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

// askDelete asks before a dead shortcut goes to the recycle bin; it does nothing once the popup of opening seq is closing or closed.
func (p *Popup) askDelete(seq int, file string) {
	if p.st != open || p.seq != seq {
		return
	}
	i := p.indexOf(file)
	if i < 0 {
		return
	}
	a, r := p.a, p.a.Rect()
	p.asking = true
	p.dialog.Ask(win.Point{X: (r.Left + r.Right) / 2, Y: (r.Top + r.Bottom) / 2}, dialog.Question{
		Title:  fmt.Sprintf("Delete \"%s\"?", p.names[i]),
		Text:   "The shortcut goes to the Recycle Bin.",
		Action: "Delete",
		Danger: true,
		Run:    func() { p.delete(a, seq, file) },
		Owner:  p.panel,
		Away: func() {
			p.asking = false
			p.deactivated()
		},
	})
	if !p.dialog.IsOpen() {
		p.asking = false
	}
}

// delete moves a shortcut of the stack of a to the recycle bin, also when the popup of opening seq closed since the answer.
func (p *Popup) delete(a Anchor, seq int, file string) {
	i := indexIn(a.Stack(), file)
	if i < 0 {
		return
	}
	a.Delete(i, func() {
		if p.st == open && p.seq == seq {
			p.dropEntry(i)
		}
	})
}

// indexOf returns the entry of a shortcut in the open stack, or -1 when it is no longer there.
func (p *Popup) indexOf(file string) int { return indexIn(p.a.Stack(), file) }

// indexIn returns the place of a shortcut in a stack, or -1.
func indexIn(s *stack.Stack, file string) int {
	return slices.IndexFunc(s.Items, func(it stack.Item) bool { return it.File == file })
}
