package dialog

import (
	"log"

	"nook/internal/win"
)

// buttonAt returns the button under a client point in pixels, packed in lParam, or none.
func (d *Dialog) buttonAt(lParam uintptr) int {
	s := float32(d.dpi) / 96
	return d.l.at(float32(int16(lParam&0xFFFF))/s, float32(int16(lParam>>16&0xFFFF))/s)
}

func (d *Dialog) mouseMove(lParam uintptr) {
	if !d.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: d.hwnd}); err != nil {
			log.Printf("dialog track mouse: %v", err)
		}
		d.tracking = true
	}
	if hover := d.buttonAt(lParam); hover != d.hover {
		d.hover = hover
		win.InvalidateRect(d.hwnd)
	}
}

func (d *Dialog) mouseLeave() {
	d.tracking, d.hover, d.pressed = false, none, none
	win.InvalidateRect(d.hwnd)
}

func (d *Dialog) mouseDown(lParam uintptr) {
	d.pressed = d.buttonAt(lParam)
	win.InvalidateRect(d.hwnd)
}

func (d *Dialog) mouseUp(lParam uintptr) {
	i := d.pressed
	d.pressed = none
	win.InvalidateRect(d.hwnd)
	if i != none && i == d.buttonAt(lParam) {
		d.answer(i == actionButton)
	}
}

// key handles the keyboard: Tab and the arrows move the focus, Enter and Space press the focused button, Esc cancels.
func (d *Dialog) key(vk uintptr) {
	switch vk {
	case win.VkEscape:
		d.Cancel()
	case win.VkTab:
		d.setFocus(1 - d.focus)
	case win.VkLeft:
		d.setFocus(actionButton)
	case win.VkRight:
		d.setFocus(cancelButton)
	case win.VkReturn, win.VkSpace:
		d.answer(d.focus == actionButton)
	}
}

func (d *Dialog) setFocus(i int) {
	d.focus = i
	win.InvalidateRect(d.hwnd)
}
