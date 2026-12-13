package popup

import (
	"golang.org/x/sys/windows"

	"nook/internal/win"
)

const (
	panelClass = "Nook.Popup"
	scrimClass = "Nook.Veil"
	tipClass   = "Nook.Tooltip"
)

var (
	// current is the popup the window procedures work on; there is one per process.
	current *Popup
	// the procedures are created once, because go allows only a limited number of callbacks.
	panelProc = windows.NewCallback(panelWndProc)
	scrimProc = windows.NewCallback(scrimWndProc)
	tipProc   = windows.NewCallback(tipWndProc)
)

func registerClasses(instance uintptr) error {
	for _, c := range []struct {
		name       string
		proc       uintptr
		background uintptr
	}{{panelClass, panelProc, 0}, {scrimClass, scrimProc, win.GetStockObject(win.BlackBrush)}, {tipClass, tipProc, 0}} {
		n, err := windows.UTF16PtrFromString(c.name)
		if err != nil {
			return err
		}
		wc := win.WndClassEx{WndProc: c.proc, Instance: instance, Cursor: win.LoadCursor(win.IdcArrow), Background: c.background, ClassName: n}
		if _, err := win.RegisterClassEx(&wc); err != nil {
			return err
		}
	}
	return nil
}

// createWindows creates the hidden veil and the hidden panel of pw x ph pixels.
func (p *Popup) createWindows(pw, ph int32) error {
	if err := p.createScrim(); err != nil {
		return err
	}
	var err error
	p.panel, err = p.newWindow(panelClass, win.WsExToolWindow|win.WsExTopmost, p.x, p.y, pw, ph)
	return err
}

// createScrim creates the veil, a black window over the work area that starts invisible; dim sets how much of it shows.
func (p *Popup) createScrim() error {
	w := p.work
	var err error
	p.scrim, err = win.CreateWindowEx(win.WsExLayered|win.WsExToolWindow|win.WsExTopmost|win.WsExNoActivate, scrimClass, "", win.WsPopup, w.Left, w.Top, w.Right-w.Left, w.Bottom-w.Top, 0, p.instance)
	if err != nil {
		return err
	}
	if err := win.DwmSetWindowAttribute(p.scrim, win.DwmwaTransitionsForceDisabled, 1); err != nil {
		return err
	}
	if err := win.DwmSetWindowAttribute(p.scrim, win.DwmwaWindowCornerPreference, win.DwmwcpDoNotRound); err != nil {
		return err
	}
	return win.SetLayeredWindowAttributes(p.scrim, 0)
}

// newWindow creates a hidden acrylic window with round corners and the dark or light frame.
func (p *Popup) newWindow(class string, ex uint32, x, y, w, h int32) (uintptr, error) {
	hwnd, err := win.CreateWindowEx(ex, class, "", win.WsPopup, x, y, w, h, 0, p.instance)
	if err != nil {
		return 0, err
	}
	dark := uint32(0)
	if p.dark {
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
			_ = win.DestroyWindow(hwnd)
			return 0, err
		}
	}
	if err := win.DwmExtendFrameIntoClientArea(hwnd, &win.Margins{Left: -1, Right: -1, Top: -1, Bottom: -1}); err != nil {
		_ = win.DestroyWindow(hwnd)
		return 0, err
	}
	// dwm shows one flat color instead of acrylic unless the window is drawn as active once before it is shown.
	win.SendMessage(hwnd, win.WmNcActivate, 1, 0)
	return hwnd, nil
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
			p.lost = false
		}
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
	case win.WmMouseWheel:
		p.wheel(int16(wParam >> 16))
		return 0
	case win.WmCaptureChanged:
		p.dragEnd()
		return 0
	case win.WmTimer:
		p.timer(wParam)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func scrimWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	p := current
	if p == nil || p.scrim == 0 || p.scrim != hwnd {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmMouseActivate:
		return win.MaNoActivate
	case win.WmLButtonDown, win.WmRButtonDown:
		p.Close()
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
