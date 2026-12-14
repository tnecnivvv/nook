package dialog

import (
	"golang.org/x/sys/windows"

	"nook/internal/glass"
	"nook/internal/win"
)

const (
	className = "Nook.Dialog"
	timerID   = 1
	frameMs   = 10
)

var (
	// current is the dialog the window procedure works on; there is one per process.
	current *Dialog
	// wndProcCallback is created once, because go allows only a limited number of callbacks.
	wndProcCallback = windows.NewCallback(wndProc)
	registered      bool
)

// createWindows creates the hidden veil, a click on which cancels, and the hidden dialog in the middle of the work area.
func (d *Dialog) createWindows(work win.Rect) error {
	if !registered {
		name, err := windows.UTF16PtrFromString(className)
		if err != nil {
			return err
		}
		wc := win.WndClassEx{WndProc: wndProcCallback, Instance: d.instance, Cursor: win.LoadCursor(win.IdcArrow), ClassName: name}
		if _, err := win.RegisterClassEx(&wc); err != nil {
			return err
		}
		registered = true
	}
	current = d
	var err error
	if d.veil, err = glass.NewVeil(d.instance, work, d.Cancel); err != nil {
		return err
	}
	ex := uint32(win.WsExToolWindow | win.WsExTopmost)
	if d.animate {
		ex |= win.WsExLayered
	}
	lw, lh := d.l.size()
	w, h := d.px(lw), d.px(lh)
	if d.hwnd, err = glass.NewWindow(d.instance, className, ex, d.dark, (work.Left+work.Right-w)/2, (work.Top+work.Bottom-h)/2, w, h); err != nil {
		return err
	}
	if d.animate {
		return win.SetLayeredWindowAttributes(d.hwnd, 0)
	}
	return nil
}

// px turns dip into pixels for the dialog's dpi.
func (d *Dialog) px(dip float32) int32 {
	return int32(dip*float32(d.dpi)/96 + 0.5)
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	d := current
	if d == nil || d.hwnd == 0 || d.hwnd != hwnd {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		d.paint()
		return 0
	case win.WmTimer:
		d.tick()
		return 0
	case win.WmNcActivate:
		// always drawn as active, so the acrylic stays while the dialog fades out behind another window.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmActivate:
		if wParam&0xFFFF == win.WaInactive {
			d.deactivated(lParam)
		}
	case win.WmMouseMove:
		d.mouseMove(lParam)
		return 0
	case win.WmMouseLeave:
		d.mouseLeave()
		return 0
	case win.WmLButtonDown:
		d.mouseDown(lParam)
		return 0
	case win.WmLButtonUp:
		d.mouseUp(lParam)
		return 0
	case win.WmKeyDown:
		d.key(wParam)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
