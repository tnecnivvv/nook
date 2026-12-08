package traymenu

import (
	"log"

	"nook/internal/win"
)

// inQuit reports whether a client point in pixels, packed in lParam, lies on the quit row.
func (m *Menu) inQuit(lParam uintptr) bool {
	x := float32(int16(lParam&0xFFFF)) * 96 / float32(m.dpi)
	y := float32(int16(lParam>>16&0xFFFF)) * 96 / float32(m.dpi)
	q := quitRect()
	return x >= q.Left && x < q.Right && y >= q.Top && y < q.Bottom
}

func (m *Menu) mouseMove(lParam uintptr) {
	if !m.tracking {
		if err := win.TrackMouseEvent(&win.TrackMouseEventData{Flags: win.TmeLeave, HWnd: m.hwnd}); err != nil {
			log.Printf("tray menu track mouse: %v", err)
		}
		m.tracking = true
	}
	hover := m.inQuit(lParam)
	if hover != m.hover || m.focus {
		m.hover, m.focus = hover, false
		win.InvalidateRect(m.hwnd)
	}
}

func (m *Menu) mouseLeave() {
	m.tracking, m.hover, m.pressed = false, false, false
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) mouseDown(lParam uintptr) {
	m.pressed = m.inQuit(lParam)
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) mouseUp(lParam uintptr) {
	if m.pressed && m.inQuit(lParam) {
		m.quit()
		return
	}
	m.pressed = false
	win.InvalidateRect(m.hwnd)
}

func (m *Menu) key(vk uintptr) {
	switch vk {
	case win.VkEscape:
		m.Close()
	case win.VkUp, win.VkDown:
		m.focus = true
		win.InvalidateRect(m.hwnd)
	case win.VkReturn, win.VkSpace:
		if m.focus {
			m.quit()
		}
	}
}
