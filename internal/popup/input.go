package popup

import (
	"log"

	"nook/internal/win"
)

// timers on the panel.
const (
	hintTimer = 1
	hintMs    = 4000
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
	if !p.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: p.panel}); err != nil {
			log.Printf("popup track mouse: %v", err)
		}
		p.tracking = true
	}
	hover := -1
	if p.st == open {
		hover = p.hit(lParam)
	}
	if hover != p.hover {
		p.hover = hover
		win.InvalidateRect(p.panel)
	}
}

func (p *Popup) mouseLeave() {
	p.tracking, p.hover, p.pressed = false, -1, -1
	win.InvalidateRect(p.panel)
}

// mouseDown presses an entry.
func (p *Popup) mouseDown(lParam uintptr) {
	p.hideHint()
	p.pressed = -1
	if p.st == open {
		p.pressed = p.hit(lParam)
	}
	win.InvalidateRect(p.panel)
}

// mouseUp starts the entry the press began on when the mouse is still over it.
func (p *Popup) mouseUp(lParam uintptr) {
	i := p.pressed
	p.pressed = -1
	win.InvalidateRect(p.panel)
	if i >= 0 && p.st == open && p.hit(lParam) == i {
		p.launch(i)
	}
}

// key handles a key press in the panel: Esc closes, the arrows move the focus and Enter starts the focused entry.
func (p *Popup) key(vk uintptr) {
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
	}
}

// moveFocus moves the keyboard focus and scrolls its row into sight; the first arrow only shows the focus on the first entry.
func (p *Popup) moveFocus(dx, dy int) {
	if !p.keys {
		p.keys, p.focus = true, 0
	} else {
		p.focus = move(p.focus, p.g.n, p.g.cols, dx, dy)
	}
	p.scroll = reveal(p.g, p.scroll, p.focus)
	win.InvalidateRect(p.panel)
}

// deactivated closes the popup when another window comes to the front, except while a start runs: the started program takes the front on purpose.
func (p *Popup) deactivated() {
	if p.launching {
		p.lost = true
		return
	}
	p.Close()
}

// showHint shows a line at the bottom of the panel for a few seconds.
func (p *Popup) showHint(text string) {
	l, err := p.write.NewTextLayout(text, p.hintFormat, p.w-2*padX-2*hintPadX, hintH)
	if err != nil {
		log.Printf("popup hint: %v", err)
		return
	}
	m, err := l.Metrics()
	l.Release()
	if err != nil {
		log.Printf("popup hint: %v", err)
		return
	}
	p.hint, p.hintW = text, m.Width
	if err := win.SetTimer(p.panel, hintTimer, hintMs); err != nil {
		log.Printf("popup hint timer: %v", err)
	}
	win.InvalidateRect(p.panel)
}

func (p *Popup) hideHint() {
	if p.hint == "" {
		return
	}
	p.hint = ""
	win.KillTimer(p.panel, hintTimer)
	win.InvalidateRect(p.panel)
}

func (p *Popup) timer(id uintptr) {
	if id == hintTimer {
		p.hideHint()
	}
}
