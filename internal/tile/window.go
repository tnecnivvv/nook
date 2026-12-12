package tile

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

const tileClass = "Nook.Tile"

var (
	// tiles finds the tile of a window in the shared window procedure.
	tiles = map[uintptr]*Tile{}
	// tileProc is created once, because go allows only a limited number of callbacks.
	tileProc = windows.NewCallback(tileWndProc)
)

// registerClass registers a window class with the arrow cursor.
func registerClass(instance uintptr, name string, proc uintptr) error {
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	wc := win.WndClassEx{WndProc: proc, Instance: instance, Cursor: win.LoadCursor(win.IdcArrow), ClassName: n}
	_, err = win.RegisterClassEx(&wc)
	return err
}

// createWindow creates the hidden tile window with acrylic, round corners and the dark or light frame.
func (t *Tile) createWindow() error {
	hwnd, err := win.CreateWindowEx(win.WsExToolWindow|win.WsExNoActivate, tileClass, "", win.WsPopup, t.x, t.y, t.size, t.size, 0, t.m.instance)
	if err != nil {
		return err
	}
	t.hwnd = hwnd
	tiles[hwnd] = t
	attrs := [][2]uint32{
		{win.DwmwaTransitionsForceDisabled, 1},
		{win.DwmwaUseImmersiveDarkMode, flag(t.m.dark)},
		{win.DwmwaWindowCornerPreference, win.DwmwcpRound},
		{win.DwmwaSystemBackdropType, win.DwmsbtTransientWindow},
	}
	for _, a := range attrs {
		if err := win.DwmSetWindowAttribute(hwnd, a[0], a[1]); err != nil {
			return err
		}
	}
	if err := win.DwmExtendFrameIntoClientArea(hwnd, &win.Margins{Left: -1, Right: -1, Top: -1, Bottom: -1}); err != nil {
		return err
	}
	// dwm shows acrylic only on active windows, and this one is never activated.
	win.SendMessage(hwnd, win.WmNcActivate, 1, 0)
	return nil
}

// keepZ holds a tile at its z-order place: at the bottom, which is right above the desktop because windows keeps the desktop below all other windows, or topmost while "show desktop" is on or a popup is open from it.
func (m *Manager) keepZ(t *Tile, lParam uintptr) {
	wp := win.WindowPosAt(lParam)
	if wp.Flags&win.SwpNoZOrder == 0 {
		wp.InsertAfter = m.zAfter(t)
	}
}

// show shows a window at the bottom of the z-order without activating it.
func show(hwnd uintptr) {
	if err := win.SetWindowPos(hwnd, win.HwndBottom, 0, 0, 0, 0, win.SwpNoMove|win.SwpNoSize|win.SwpNoActivate|win.SwpShowWindow); err != nil {
		log.Printf("tile show: %v", err)
	}
}

// flag turns a bool into the 4 byte BOOL that dwm attributes take.
func flag(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

func tileWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	t := tiles[hwnd]
	if t == nil {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		t.paint()
		return 0
	case win.WmNcActivate:
		// always drawn as active, so the acrylic stays when another window gets the focus.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmMouseActivate:
		return win.MaNoActivate
	case win.WmWindowPosChanging:
		t.m.keepZ(t, lParam)
	case win.WmMouseMove:
		t.mouseMove()
		return 0
	case win.WmMouseLeave:
		t.mouseLeave()
		return 0
	case win.WmLButtonDown:
		t.mouseDown()
		return 0
	case win.WmLButtonUp:
		t.mouseUp()
		return 0
	case win.WmCaptureChanged:
		t.captureLost()
		return 0
	case win.WmTimer:
		if wParam == slideTimer {
			t.step()
		}
		return 0
	case win.WmDpiChanged:
		t.dpiChanged(uint32(wParam&0xFFFF), win.RectAt(lParam))
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
