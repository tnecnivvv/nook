package popup

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/win"
)

// timers on the panel.
const (
	hintTimer  = 1
	hintMs     = 4000
	barTimer   = 2
	barMs      = 1000 // how long the scroll bar stays after the last scroll while the mouse is outside
	tipTimer   = 3
	caretTimer = 4
)

// point turns a client point in pixels, packed in lParam, into dip.
func (p *Popup) point(lParam uintptr) (x, y float32) {
	s := float32(p.dpi) / 96
	return float32(int16(lParam&0xFFFF)) / s, float32(int16(lParam>>16&0xFFFF)) / s
}

// hit returns the entry under a client point packed in lParam, or -1.
func (p *Popup) hit(lParam uintptr) int {
	x, y := p.point(lParam)
	return p.g.at(x, y, p.scroll)
}

func (p *Popup) mouseMove(lParam uintptr) {
	p.mouse = lParam
	if !p.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: p.panel}); err != nil {
			log.Printf("popup track mouse: %v", err)
		}
		p.tracking = true
	}
	x, y := p.point(lParam)
	if p.dragging {
		p.setScroll(drag(p.g, p.dragFrom, y-p.dragY))
		return
	}
	on, wide, hover := p.g.maxScroll() > 0, onBar(p.g, x, y), -1
	if p.st == open {
		hover = p.hit(lParam)
	}
	if on != p.barOn || wide != p.barWide || hover != p.hover {
		p.barOn, p.barWide = on, wide
		if hover != p.hover {
			p.hover = hover
			p.hoverChanged()
		}
		win.InvalidateRect(p.panel)
	}
}

func (p *Popup) mouseLeave() {
	p.hideTip()
	p.tracking, p.hover, p.pressed = false, -1, -1
	if !p.dragging {
		p.barOn, p.barWide = false, false
	}
	win.InvalidateRect(p.panel)
}

// mouseDown places the caret in the title field, starts renaming on the title, grabs the thumb of the scroll bar or presses an entry; a click outside the field keeps the new title first, and one on the track beside the thumb does nothing.
func (p *Popup) mouseDown(lParam uintptr) {
	p.hideHint()
	p.hideTip()
	p.closeMenu()
	p.pressed = -1
	x, y := p.point(lParam)
	if p.ed != nil {
		if inside(p.fieldRect(), x, y) {
			p.editClick(x, y)
			return
		}
		p.finishEdit(true)
	} else if inside(p.g.title(), x, y) {
		p.startEdit()
		return
	}
	if p.st == open {
		p.pressed = p.hit(lParam)
		if onBar(p.g, x, y) {
			p.grab(y)
		}
	}
	win.InvalidateRect(p.panel)
}

// grab begins dragging the thumb of the scroll bar when y is on it.
func (p *Popup) grab(y float32) {
	_, thumb, ok := bar(p.g, p.scroll, true)
	if !ok || y < thumb.Top || y >= thumb.Bottom {
		return
	}
	p.dragging, p.dragY, p.dragFrom = true, y, p.scroll
	win.SetCapture(p.panel)
}

// mouseUp lets go of the thumb, or starts the entry the press began on when the mouse is still over it.
func (p *Popup) mouseUp(lParam uintptr) {
	if p.dragging {
		win.ReleaseCapture()
		return
	}
	i := p.pressed
	p.pressed = -1
	win.InvalidateRect(p.panel)
	if i >= 0 && p.st == open && p.hit(lParam) == i {
		p.launch(i)
	}
}

// dragEnd ends a thumb drag when the panel loses the mouse capture, which ReleaseCapture causes too.
func (p *Popup) dragEnd() {
	if !p.dragging {
		return
	}
	p.dragging = false
	if x, y := p.point(p.mouse); inside(d2d.RectF{Right: p.w, Bottom: p.h}, x, y) {
		p.mouseMove(p.mouse)
		return
	}
	p.tracking, p.barWide = false, false
	p.showBar()
}

// wheel scrolls by a wheel turn of delta.
func (p *Popup) wheel(delta int16) {
	if p.st == open && !p.dragging {
		p.setScroll(wheel(p.scroll, delta, p.g.maxScroll()))
	}
}

// setScroll moves the content to offset s, shows the scroll bar and finds the entry that is now under the mouse.
func (p *Popup) setScroll(s float32) {
	if s == p.scroll {
		return
	}
	p.scroll = s
	if p.tracking && !p.dragging {
		p.hover = p.hit(p.mouse)
		p.hoverChanged()
	}
	p.showBar()
}

// showBar shows the scroll bar and lets the timer hide it again when the mouse is outside the panel.
func (p *Popup) showBar() {
	p.barOn = true
	if err := win.SetTimer(p.panel, barTimer, barMs); err != nil {
		log.Printf("popup bar timer: %v", err)
	}
	win.InvalidateRect(p.panel)
}

// key handles a key press in the panel: while renaming it goes to the title field, else Esc closes, the arrows move the focus, Enter starts the focused entry and F2 renames.
func (p *Popup) key(vk uintptr) {
	if p.ed != nil {
		p.editKey(vk)
		return
	}
	switch vk {
	case win.VkEscape:
		p.Close()
		return
	case win.VkLeft:
		p.moveFocus(-1, 0)
	case win.VkRight:
		p.moveFocus(1, 0)
	case win.VkUp:
		p.moveFocus(0, -1)
	case win.VkDown:
		p.moveFocus(0, 1)
	case win.VkReturn:
		if p.keys && p.focus >= 0 && p.st == open {
			p.launch(p.focus)
		}
	case win.VkF2:
		p.startEdit()
	}
}

// moveFocus moves the keyboard focus and scrolls its row into sight; the first arrow only shows the focus on the first entry.
func (p *Popup) moveFocus(dx, dy int) {
	if !p.keys {
		p.keys, p.focus = true, 0
	} else {
		p.focus = move(p.focus, p.g.n, p.g.cols, dx, dy)
	}
	p.setScroll(reveal(p.g, p.scroll, p.focus))
	win.InvalidateRect(p.panel)
}

// deactivated closes the popup when another window comes to the front, except for its own menu, a question about an entry and while a start runs: the started program takes the front on purpose.
func (p *Popup) deactivated() {
	if p.menu.IsOpen() || p.asking {
		return
	}
	if p.launching {
		p.lost = true
		return
	}
	p.Close()
}

// showHint says under entry i for a few seconds that it could not be opened.
func (p *Popup) showHint(i int) {
	p.hint = i
	if err := win.SetTimer(p.panel, hintTimer, hintMs); err != nil {
		log.Printf("popup hint timer: %v", err)
	}
	win.InvalidateRect(p.panel)
}

func (p *Popup) hideHint() {
	if p.hint < 0 {
		return
	}
	p.hint = -1
	win.KillTimer(p.panel, hintTimer)
	win.InvalidateRect(p.panel)
}

func (p *Popup) timer(id uintptr) {
	switch id {
	case hintTimer:
		p.hideHint()
	case barTimer:
		win.KillTimer(p.panel, barTimer)
		if !p.tracking && !p.dragging {
			p.barOn = false
			win.InvalidateRect(p.panel)
		}
	case tipTimer:
		win.KillTimer(p.panel, tipTimer)
		p.showTip()
	case caretTimer:
		p.blink()
	}
}
