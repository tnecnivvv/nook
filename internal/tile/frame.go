package tile

import (
	"log"
	"time"

	"golang.org/x/sys/windows"

	"nook/internal/d2d"
	"nook/internal/glass"
	"nook/internal/msgwin"
	"nook/internal/win"
)

const frameClass = "Nook.Frame"

// glideDuration is how long the frame takes to the next cell.
const glideDuration = 120 * time.Millisecond

var (
	// frames finds the frame of a window in the shared window procedure.
	frames = map[uintptr]*cellFrame{}
	// frameProc is made once, go allows only a limited number of callbacks.
	frameProc = windows.NewCallback(frameWndProc)
)

// cellFrame is the glass over the cell a dragged shortcut gets.
// It exists only during a drag, the mouse goes through it.
type cellFrame struct {
	m      *Manager
	hwnd   uintptr
	target *d2d.Target
	size   int32
	on     bool // shown or fading in

	at, from, to win.Point // top left in screen pixels
	moveAt       time.Time
	alpha, was   int32 // opacity now and when the fade began
	fadeAt       time.Time
	anim         msgwin.Animation
}

// newCellFrame creates the hidden frame.
func newCellFrame(m *Manager) (*cellFrame, error) {
	f := &cellFrame{m: m}
	var err error
	f.hwnd, err = glass.NewWindow(m.instance, frameClass, win.WsExLayered|win.WsExTransparent|win.WsExToolWindow|win.WsExNoActivate, m.dark, 0, 0, 1, 1)
	if err != nil {
		return nil, err
	}
	frames[f.hwnd] = f
	if f.target, err = m.factory.NewTarget(f.hwnd, 1, 1, 96); err == nil {
		err = win.SetLayeredWindowAttributes(f.hwnd, 0)
	}
	if err != nil {
		f.destroy()
		return nil, err
	}
	return f, nil
}

// show moves the frame to a cell, gliding when it already shows.
// Like hide and destroy it does nothing on nil.
func (f *cellFrame) show(at win.Point, size int32) {
	if f == nil || f.on && at == f.to && size == f.size {
		return
	}
	now := time.Now()
	f.from, f.to, f.moveAt = f.at, at, now
	// a cell of another size is on a monitor with another scaling.
	if !f.on || size != f.size {
		f.from, f.at = at, at
	}
	if size != f.size {
		f.size = size
		if err := f.target.Resize(uint32(size), uint32(size)); err != nil {
			log.Printf("drag frame resize: %v", err)
		}
	}
	f.place()
	if !f.on {
		f.on, f.was, f.fadeAt = true, f.alpha, now
	}
	f.run()
}

// hide fades the frame out.
func (f *cellFrame) hide() {
	if f == nil || !f.on {
		return
	}
	f.on, f.was, f.fadeAt = false, f.alpha, time.Now()
	f.run()
}

// run starts the frames, or shows the end when animations are off.
func (f *cellFrame) run() {
	if win.AnimationsEnabled() {
		f.anim.Start(f.step)
		return
	}
	f.moveAt, f.fadeAt = f.moveAt.Add(-glideDuration), f.fadeAt.Add(-fadeDuration)
	f.step()
}

// step draws one frame of glide and fade and reports whether more follow.
func (f *cellFrame) step() bool {
	if f.hwnd == 0 {
		return false
	}
	move, fade := share(f.moveAt, glideDuration), share(f.fadeAt, fadeDuration)
	if at := slidePoint(f.from, f.to, move); at != f.at {
		f.at = at
		f.place()
	}
	end := int32(0)
	if f.on {
		end = 255
	}
	if a := ease(f.was, end, fade); a != f.alpha {
		f.alpha = a
		if err := win.SetLayeredWindowAttributes(f.hwnd, byte(a)); err != nil {
			log.Printf("drag frame opacity: %v", err)
		}
	}
	if !f.on && fade >= 1 {
		win.ShowWindow(f.hwnd, win.SwHide)
		return false
	}
	return move < 1 || fade < 1
}

// place shows the window at its spot, right above the desktop.
func (f *cellFrame) place() {
	if err := win.SetWindowPos(f.hwnd, f.m.zDesktop(), f.at.X, f.at.Y, f.size, f.size, win.SwpNoActivate|win.SwpShowWindow); err != nil {
		log.Printf("drag frame place: %v", err)
	}
}

func (f *cellFrame) paint() {
	var ps win.PaintStruct
	win.BeginPaint(f.hwnd, &ps)
	defer win.EndPaint(f.hwnd, &ps)
	if f.target == nil {
		return
	}
	f.target.BeginDraw()
	f.target.Clear(f.m.tints().over)
	if err := f.target.EndDraw(); err != nil {
		log.Printf("drag frame paint: %v", err)
	}
}

func (f *cellFrame) destroy() {
	if f == nil || f.hwnd == 0 {
		return
	}
	f.target.Release()
	f.target = nil
	hwnd := f.hwnd
	f.hwnd = 0
	delete(frames, hwnd)
	if err := win.DestroyWindow(hwnd); err != nil {
		log.Printf("drag frame destroy: %v", err)
	}
}

func frameWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	f := frames[hwnd]
	if f == nil {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		f.paint()
		return 0
	case win.WmNcActivate:
		// always drawn as active, else the acrylic goes with the focus.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmDpiChanged:
		// its size comes from the cell.
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
