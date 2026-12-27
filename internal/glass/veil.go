package glass

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

const (
	veilClass = "Nook.Veil"
	veilDim   = 0.30 // black over the desktop at level 1
)

var (
	// veils finds the veil of a window in the shared window procedure.
	veils = map[uintptr]*Veil{}
	// veilProc is created once, because go allows only a limited number of callbacks.
	veilProc       = windows.NewCallback(veilWndProc)
	veilRegistered bool
)

// Veil is a black window that darkens the work area of a monitor; windows blends it, so nothing is drawn. A nil veil does nothing.
type Veil struct {
	hwnd    uintptr
	click   func()
	level   float64
	through bool
}

// NewVeil creates a hidden veil over work that is still invisible after Show; click runs when a mouse button goes down on it.
func NewVeil(instance uintptr, work win.Rect, click func()) (*Veil, error) {
	if err := registerVeil(instance); err != nil {
		return nil, err
	}
	hwnd, err := win.CreateWindowEx(win.WsExLayered|win.WsExToolWindow|win.WsExTopmost|win.WsExNoActivate, veilClass, "", win.WsPopup,
		work.Left, work.Top, work.Right-work.Left, work.Bottom-work.Top, 0, instance)
	if err != nil {
		return nil, err
	}
	v := &Veil{hwnd: hwnd, click: click}
	veils[hwnd] = v
	if err := v.setup(); err != nil {
		v.Destroy()
		return nil, err
	}
	return v, nil
}

func registerVeil(instance uintptr) error {
	if veilRegistered {
		return nil
	}
	name, err := windows.UTF16PtrFromString(veilClass)
	if err != nil {
		return err
	}
	wc := win.WndClassEx{WndProc: veilProc, Instance: instance, Cursor: win.LoadCursor(win.IdcArrow), Background: win.GetStockObject(win.BlackBrush), ClassName: name}
	if _, err := win.RegisterClassEx(&wc); err != nil {
		return err
	}
	veilRegistered = true
	return nil
}

// setup turns off the fade and the round corners of windows and makes the veil fully transparent.
func (v *Veil) setup() error {
	if err := win.DwmSetWindowAttribute(v.hwnd, win.DwmwaTransitionsForceDisabled, 1); err != nil {
		return err
	}
	if err := win.DwmSetWindowAttribute(v.hwnd, win.DwmwaWindowCornerPreference, win.DwmwcpDoNotRound); err != nil {
		return err
	}
	return win.SetLayeredWindowAttributes(v.hwnd, 0)
}

// Show shows the veil without taking the focus.
func (v *Veil) Show() {
	if v != nil {
		win.ShowWindow(v.hwnd, win.SwShowNoActivate)
	}
}

// SetLevel darkens the desktop by level, from 0 for not at all to 1 for fully.
func (v *Veil) SetLevel(level float64) {
	if v == nil {
		return
	}
	v.level = level
	if v.through {
		return
	}
	if err := win.SetLayeredWindowAttributes(v.hwnd, byte(veilDim*level*255+0.5)); err != nil {
		log.Printf("veil: %v", err)
	}
}

// SetThrough makes the veil invisible and lets the mouse and drags through.
// Off brings back the last level.
func (v *Veil) SetThrough(on bool) {
	if v == nil || v.through == on {
		return
	}
	if err := win.SetClickThrough(v.hwnd, on); err != nil {
		log.Printf("veil: %v", err)
	}
	level := v.level
	if on {
		v.SetLevel(0)
	}
	v.through = on
	v.SetLevel(level)
}

// Destroy removes the veil.
func (v *Veil) Destroy() {
	if v == nil {
		return
	}
	// removed first, so the messages DestroyWindow sends no longer reach the veil.
	delete(veils, v.hwnd)
	if err := win.DestroyWindow(v.hwnd); err != nil {
		log.Printf("veil destroy: %v", err)
	}
}

func veilWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	v := veils[hwnd]
	if v == nil {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmMouseActivate:
		return win.MaNoActivate
	case win.WmLButtonDown, win.WmRButtonDown:
		v.click()
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
