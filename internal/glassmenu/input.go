package glassmenu

import (
	"log"

	"nook/internal/win"
)

// rowAt returns the row under a client point in pixels, packed in lParam, or none.
func (m *Menu) rowAt(lParam uintptr) int {
	x := float32(int16(lParam&0xFFFF)) * 96 / float32(m.dpi)
	y := float32(int16(lParam>>16&0xFFFF)) * 96 / float32(m.dpi)
	return m.rows.at(x, y)
}

func (m *Menu) mouseMove(lParam uintptr) {
	if !m.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: m.hwnd}); err != nil {
			log.Printf("menu track mouse: %v", err)
		}
		m.tracking = true
	}
	hover := m.rowAt(lParam)
	if hover != m.hover || m.focus != none {
		m.hover, m.focus = hover, none
		win.InvalidateRect(m.hwnd)
	}
}

func (m *Menu) mouseLeave() {
	m.tracking, m.hover, m.pressed = false, none, none
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) mouseDown(lParam uintptr) {
	m.pressed = m.rowAt(lParam)
	m.hover, m.focus = m.pressed, none
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) mouseUp(lParam uintptr) {
	if m.pressed != none && m.pressed == m.rowAt(lParam) {
		m.run(m.pressed)
		return
	}
	m.pressed = none
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) key(vk uintptr) {
	switch vk {
	case win.VkEscape:
		m.Cancel()
	case win.VkUp:
		m.move(-1)
	case win.VkDown:
		m.move(1)
	case win.VkReturn, win.VkSpace:
		if m.focus != none {
			m.run(m.focus)
		}
	}
}

// move selects the next row in direction d, counted from the row under the mouse when the keyboard has none yet.
func (m *Menu) move(d int) {
	from := m.focus
	if from == none {
		from = m.hover
	}
	m.focus, m.hover = m.rows.step(from, d), none
	win.InvalidateRect(m.hwnd)
}
