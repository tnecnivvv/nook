package glassmenu

import (
	"golang.org/x/sys/windows"

	"nook/internal/glass"
	"nook/internal/win"
)

const className = "Nook.Menu"

var (
	// menus finds the menu of a window in the shared window procedure; one can still fade out while another opens.
	menus = map[uintptr]*Menu{}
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
	hwnd, err := glass.NewWindow(m.instance, className, exStyle, m.dark, m.x, y, m.w, m.h)
	if err != nil {
		return err
	}
	m.hwnd = hwnd
	menus[hwnd] = m
	if m.animate {
		return win.SetLayeredWindowAttributes(hwnd, 0)
	}
	return nil
}

// place sizes the menu for the monitor of a point and puts it above or at that point, inside the work area.
func (m *Menu) place(p win.Point, above bool) error {
	monitor := win.MonitorFromPoint(p, win.MonitorDefaultToNearest)
	var mi win.MonitorInfo
	if err := win.GetMonitorInfo(monitor, &mi); err != nil {
		return err
	}
	dpi, err := win.DpiForMonitor(monitor)
	if err != nil {
		return err
	}
	m.dpi = dpi
	m.w, m.h = m.px(m.rows.width()), m.px(m.rows.height())
	if above {
		m.x, m.y = placeAbove(mi.Work, p, m.w, m.h, m.px(anchorGap))
	} else {
		m.x, m.y = placeAt(mi.Work, p, m.w, m.h)
	}
	return nil
}

// px turns dip into pixels for the menu's dpi.
func (m *Menu) px(dip float32) int32 {
	return int32(dip*float32(m.dpi)/96 + 0.5)
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	m := menus[hwnd]
	if m == nil {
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
			m.deactivated(lParam)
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
