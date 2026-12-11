package tile

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/d2d"
	"nook/internal/win"
)

const labelClass = "Nook.TileLabel"

// look of the label: the font when windows gives none, the height in font sizes and the shadow offset in dip.
const (
	fallbackFont     = "Segoe UI"
	fallbackFontSize = 12
	// labelEm fits two lines of segoe ui but not a third, so directwrite ends the second line with an ellipsis.
	labelEm     = 3.3
	shadowShift = 1
)

var (
	labelText   = d2d.ColorF{R: 1, G: 1, B: 1, A: 1}
	labelShadow = d2d.ColorF{A: 0.55}

	// labelProc is created once, because go allows only a limited number of callbacks.
	labelProc = windows.NewCallback(win.DefWindowProc)
)

// label is the name under a tile: a click-through layered window with white text and a dark shadow, like the names of desktop icons.
type label struct {
	t    *Tile
	hwnd uintptr
	w    float64 // width in dip the label was last drawn with
}

// newLabel creates the hidden label of a tile, owned by the tile so windows keeps it right above the tile and its shadow; a stack without a name gets none.
func (t *Tile) newLabel() error {
	if t.stack.Name == "" {
		return nil
	}
	hwnd, err := win.CreateWindowEx(win.WsExLayered|win.WsExTransparent|win.WsExToolWindow|win.WsExNoActivate, labelClass, "", win.WsPopup, 0, 0, 0, 0, t.hwnd, t.m.instance)
	if err != nil {
		return err
	}
	t.label = &label{t: t, hwnd: hwnd}
	return t.label.draw()
}

// show shows the label without activating it and leaves its place in the z-order to windows, which puts an owned window above its owner; it does nothing on a nil label.
func (l *label) show() {
	if l == nil {
		return
	}
	if err := win.SetWindowPos(l.hwnd, 0, 0, 0, 0, 0, win.SwpNoMove|win.SwpNoSize|win.SwpNoZOrder|win.SwpNoActivate|win.SwpShowWindow); err != nil {
		log.Printf("tile %s label show: %v", l.t.stack.ID, err)
	}
}

// hide hides the label; it does nothing on a nil label.
func (l *label) hide() {
	if l == nil {
		return
	}
	win.ShowWindow(l.hwnd, win.SwHide)
}

// draw renders the name into a new bitmap and hands it to windows together with the label's position and size.
func (l *label) draw() error {
	t := l.t
	w, h := t.m.lay.label, t.m.labelH
	r := labelRect(t.x, t.y, t.size, t.dpi, w, h)
	pw, ph := r.Right-r.Left, r.Bottom-r.Top
	dc, err := win.NewMemDC(pw, ph)
	if err != nil {
		return err
	}
	defer dc.Close()
	target, err := t.m.factory.NewDCTarget(t.dpi)
	if err != nil {
		return err
	}
	defer target.Release()
	if err := target.BindDC(dc.DC, pw, ph); err != nil {
		return err
	}
	fw, fh := float32(w), float32(h)
	text := d2d.RectF{Right: fw - shadowShift, Bottom: fh - shadowShift}
	shadow := d2d.RectF{Left: shadowShift, Top: shadowShift, Right: fw, Bottom: fh}
	target.BeginDraw()
	target.Clear(d2d.ColorF{})
	err = target.DrawText(t.stack.Name, t.m.labelFormat, shadow, labelShadow)
	if e := target.DrawText(t.stack.Name, t.m.labelFormat, text, labelText); err == nil {
		err = e
	}
	if e := target.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err := win.UpdateLayeredWindow(l.hwnd, dc.DC, r.Left, r.Top, pw, ph); err != nil {
		return err
	}
	l.w = w
	return nil
}

// follow moves the label under its tile, and draws it again when the grid cell and with it the label width changed since the last drawing; it does nothing on a nil label.
func (l *label) follow() {
	if l == nil {
		return
	}
	if l.w != l.t.m.lay.label {
		if err := l.draw(); err != nil {
			log.Printf("tile %s label: %v", l.t.stack.ID, err)
		}
		return
	}
	r := labelRect(l.t.x, l.t.y, l.t.size, l.t.dpi, l.t.m.lay.label, l.t.m.labelH)
	if err := win.SetWindowPos(l.hwnd, 0, r.Left, r.Top, 0, 0, win.SwpNoSize|win.SwpNoZOrder|win.SwpNoActivate); err != nil {
		log.Printf("tile %s label move: %v", l.t.stack.ID, err)
	}
}

// destroy closes the label window; it does nothing on a nil label.
func (l *label) destroy() {
	if l == nil {
		return
	}
	if err := win.DestroyWindow(l.hwnd); err != nil {
		log.Printf("tile %s label destroy: %v", l.t.stack.ID, err)
	}
}
