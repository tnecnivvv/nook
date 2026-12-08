package traymenu

import (
	"golang.org/x/sys/windows"

	"nook/internal/win"
)

const className = "Nook.TrayMenu"

var (
	// current is the menu the window procedure works on; there is one tray menu per process.
	current *Menu
	// wndProcCallback is created once, because go allows only a limited number of callbacks.
	wndProcCallback = windows.NewCallback(wndProc)
	registered      bool
)

// createWindow creates the hidden popup window with acrylic, round corners and the dark or light frame.
func (m *Menu) createWindow() error {
	if !registered {
		name, err := windows.UTF16PtrFromString(className)
		if err != nil {
			return err
		}
		wc := win.WndClassEx{WndProc: wndProcCallback, Instance: m.instance, Cursor: win.LoadCursor(win.IdcArrow), ClassName: name}
		if _, err := win.RegisterClassEx(&wc); err != nil {
			return err
		}
		registered = true
	}
	exStyle := uint32(win.WsExToolWindow | win.WsExTopmost)
	y := m.y
	if m.animate {
		exStyle |= win.WsExLayered
		y += m.px(slide)
	}
	hwnd, err := win.CreateWindowEx(exStyle, className, "", win.WsPopup, m.x, y, m.w, m.h, 0, m.instance)
	if err != nil {
		return err
	}
	m.hwnd = hwnd
	if m.animate {
		if err := win.SetLayeredWindowAttributes(hwnd, 0); err != nil {
			return err
		}
	}
	dark := uint32(0)
	if m.dark {
		dark = 1
	}
	attrs := [][2]uint32{
		{win.DwmwaTransitionsForceDisabled, 1},
		{win.DwmwaUseImmersiveDarkMode, dark},
		{win.DwmwaWindowCornerPreference, win.DwmwcpRound},
		{win.DwmwaSystemBackdropType, win.DwmsbtTransientWindow},
	}
	for _, a := range attrs {
		if err := win.DwmSetWindowAttribute(hwnd, a[0], a[1]); err != nil {
			return err
		}
	}
	return win.DwmExtendFrameIntoClientArea(hwnd, &win.Margins{Left: -1, Right: -1, Top: -1, Bottom: -1})
}

// place sizes the menu for the monitor of the anchor and puts it above the anchor, inside the work area.
func (m *Menu) place(anchorX, anchorY int32) error {
	monitor := win.MonitorFromPoint(win.Point{X: anchorX, Y: anchorY}, win.MonitorDefaultToNearest)
	var mi win.MonitorInfo
	if err := win.GetMonitorInfo(monitor, &mi); err != nil {
		return err
	}
	dpi, err := win.DpiForMonitor(monitor)
	if err != nil {
		return err
	}
	m.dpi = dpi
	m.w, m.h = m.px(menuWidth), m.px(menuHeight)
	gap := m.px(anchorGap)
	work := mi.Work
	m.x = max(work.Left+gap, min(anchorX-m.w/2, work.Right-gap-m.w))
	m.y = max(work.Top+gap, min(anchorY, work.Bottom)-gap-m.h)
	return nil
}

// px turns dip into pixels for the menu's dpi.
func (m *Menu) px(dip float32) int32 {
	return int32(dip*float32(m.dpi)/96 + 0.5)
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	m := current
	if m == nil || m.hwnd == 0 || m.hwnd != hwnd {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		m.paint()
		return 0
	case win.WmTimer:
		m.tick()
		return 0
	case win.WmActivate:
		if wParam&0xFFFF == win.WaInactive {
			m.Close()
		}
	case win.WmMouseMove:
		m.mouseMove(lParam)
		return 0
	case win.WmMouseLeave:
		m.mouseLeave()
		return 0
	case win.WmLButtonDown, win.WmRButtonDown:
		m.mouseDown(lParam)
		return 0
	case win.WmLButtonUp, win.WmRButtonUp:
		m.mouseUp(lParam)
		return 0
	case win.WmKeyDown:
		m.key(wParam)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
