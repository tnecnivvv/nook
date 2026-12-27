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
	barMs      = 1000 // how long the scroll bar stays after the last scroll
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
	if p.carry != nil {
		return
	}
	if p.pressed >= 0 && p.pastDrag(lParam) {
		p.askPickUp()
		return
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

// mouseDown handles a press on the title, the scroll bar or an entry.
// A press outside the field keeps the new title first.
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
		if p.pressed = p.hit(lParam); p.pressed >= 0 {
			// a quick drag can be out of the panel before it counts as one.
			p.down = lParam
			win.SetCapture(p.panel)
		}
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

// mouseUp lets go of the thumb or starts the pressed entry under the mouse.
func (p *Popup) mouseUp(lParam uintptr) {
	if p.dragging {
		win.ReleaseCapture()
		return
	}
	i := p.pressed
	p.pressed = -1
	win.ReleaseCapture()
	win.InvalidateRect(p.panel)
	if i >= 0 && p.st == open && p.hit(lParam) == i {
		p.launch(i)
	}
}

// captureLost ends a press or a thumb drag when the capture is gone.
func (p *Popup) captureLost() {
	p.eatRight = false
	if p.pressed >= 0 {
		p.pressed = -1
		win.InvalidateRect(p.panel)
	}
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
	if p.st == open && !p.dragging && p.carry == nil {
		p.setScroll(wheel(p.scroll, delta, p.g.maxScroll()))
	}
}

// setScroll moves the content and finds the entry now under the mouse.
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

// showBar shows the scroll bar until the timer or the mouse hides it.
func (p *Popup) showBar() {
	p.barOn = true
	if err := win.SetTimer(p.panel, barTimer, barMs); err != nil {
		log.Printf("popup bar timer: %v", err)
	}
	win.InvalidateRect(p.panel)
}

// key handles a key press, which goes to the title field while renaming.
func (p *Popup) key(vk uintptr) {
	if p.carry != nil {
		return
	}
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

// moveFocus moves the keyboard focus and scrolls to it, first to entry 0.
func (p *Popup) moveFocus(dx, dy int) {
	if p.g.n == 0 {
		return
	}
	if !p.keys {
		p.keys, p.focus = true, 0
	} else {
		p.focus = move(p.focus, p.g.n, p.g.cols, dx, dy)
	}
	p.setScroll(reveal(p.g, p.scroll, p.focus))
	win.InvalidateRect(p.panel)
}

// deactivated closes the popup unless its own menu, question or start did it.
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

// showHint says under entry i for a while that it could not be opened.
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
