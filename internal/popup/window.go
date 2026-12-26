package popup

import (
	"golang.org/x/sys/windows"

	"nook/internal/glass"
	"nook/internal/win"
)

const (
	panelClass = "Nook.Popup"
	tipClass   = "Nook.Tooltip"
)

var (
	// current is the popup the window procedures work on; there is one per process.
	current *Popup
	// the procedures are created once, because go allows only a limited number of callbacks.
	panelProc = windows.NewCallback(panelWndProc)
	tipProc   = windows.NewCallback(tipWndProc)
)

func registerClasses(instance uintptr) error {
	for _, c := range []struct {
		name string
		proc uintptr
	}{{panelClass, panelProc}, {tipClass, tipProc}} {
		n, err := windows.UTF16PtrFromString(c.name)
		if err != nil {
			return err
		}
		wc := win.WndClassEx{WndProc: c.proc, Instance: instance, Cursor: win.LoadCursor(win.IdcArrow), ClassName: n}
		if _, err := win.RegisterClassEx(&wc); err != nil {
			return err
		}
	}
	return nil
}

// createWindows creates the hidden veil, a click on which closes an open menu or else the popup, and the hidden panel of pw x ph pixels.
func (p *Popup) createWindows(pw, ph int32) error {
	var err error
	if p.veil, err = glass.NewVeil(p.instance, p.work, p.clickBeside); err != nil {
		return err
	}
	p.panel, err = glass.NewWindow(p.instance, panelClass, win.WsExToolWindow|win.WsExTopmost, p.dark, p.x, p.y, pw, ph)
	return err
}

func panelWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	p := current
	if p == nil || p.panel == 0 || p.panel != hwnd {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		p.paintPanel()
		return 0
	case win.WmNcActivate:
		// always drawn as active, so the acrylic stays while a started program takes the focus.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmActivate:
		if wParam&0xFFFF == win.WaInactive {
			p.deactivated()
		} else {
			p.lost, p.marked, p.asking = false, -1, false
			win.InvalidateRect(p.panel)
		}
	case win.WmMouseActivate:
		// a left click beside an open menu only closes the menu and starts nothing.
		if p.menu.IsOpen() && uint32(lParam>>16&0xFFFF) == win.WmLButtonDown {
			return win.MaActivateAndEat
		}
	case win.WmContextMenu:
		p.contextMenu(lParam)
		return 0
	case win.WmKeyDown:
		p.key(wParam)
		return 0
	case win.WmChar:
		p.editChar(uint16(wParam))
		return 0
	case win.WmMouseMove:
		p.mouseMove(lParam)
		return 0
	case win.WmMouseLeave:
		p.mouseLeave()
		return 0
	case win.WmLButtonDown:
		p.mouseDown(lParam)
		return 0
	case win.WmLButtonUp:
		p.mouseUp(lParam)
		return 0
	case win.WmRButtonUp:
		if p.eatRight {
			win.ReleaseCapture()
			return 0
		}
	case win.WmMouseWheel:
		p.wheel(int16(wParam >> 16))
		return 0
	case win.WmCaptureChanged:
		p.captureLost()
		return 0
	case win.WmTimer:
		p.timer(wParam)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func tipWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	p := current
	if p == nil || p.tip == nil || p.tip.hwnd != hwnd {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		p.paintTip()
		return 0
	case win.WmNcActivate:
		// always drawn as active, because the tooltip is never activated and dwm shows acrylic only on active windows.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmNcHitTest:
		// the mouse goes through to the panel, so the tooltip never takes the hover or a click from an entry.
		return win.HtTransparent
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
