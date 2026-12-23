package tile

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/drop"
	"nook/internal/glass"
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

// createWindow creates the hidden glass window, which takes drops.
// Note: when windows refuses the drops, the tile works without them.
func (t *Tile) createWindow() error {
	hwnd, err := glass.NewWindow(t.m.instance, tileClass, win.WsExToolWindow|win.WsExNoActivate, t.m.dark, t.x, t.y, t.size, t.size)
	if err != nil {
		return err
	}
	t.hwnd = hwnd
	tiles[hwnd] = t
	if err := drop.Register(hwnd, t); err != nil {
		log.Printf("tile %s drops: %v", t.stack.ID, err)
	}
	return nil
}

// keepZ holds a tile at its z-order place, see [Manager.zAfter].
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
		// always drawn as active, else the acrylic goes with the focus.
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
	case win.WmRButtonUp:
		t.contextMenu()
		return 0
	case win.WmCaptureChanged:
		t.captureLost()
		return 0
	case win.WmTimer:
		switch wParam {
		case slideTimer:
			t.step()
		case swellTimer:
			t.stepSwell()
		}
		return 0
	case wmDropped:
		t.addDropped()
		return 0
	case win.WmDpiChanged:
		t.dpiChanged(uint32(wParam&0xFFFF), win.RectAt(lParam))
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
