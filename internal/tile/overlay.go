package tile

import (
	"log"
	"time"

	"golang.org/x/sys/windows"

	"nook/internal/d2d"
	"nook/internal/drop"
	"nook/internal/glass"
	"nook/internal/icon"
	"nook/internal/win"
)

const overlayClass = "Nook.Overlay"

// wmOverlayIcons tells the hidden window that icons for the glass are ready.
const wmOverlayIcons = win.WmApp + 8

// timers on the overlay window.
const (
	followTimer = 1
	followMs    = 15
	fadeTimer   = 2
	endTimer    = 3
	endMs       = 400
)

const (
	fadeDuration   = 80 * time.Millisecond
	shrinkDuration = 140 * time.Millisecond

	// at 0 the window would no longer be under the mouse.
	hiddenAlpha = 1
)

var (
	// overlays finds the overlay of a window in the shared window procedure.
	overlays = map[uintptr]*overlay{}
	// overlayProc is made once, go allows only a limited number of callbacks.
	overlayProc = windows.NewCallback(overlayWndProc)
)

// overlayKey names an icon for the glass: the shortcut and the size in pixels.
type overlayKey struct {
	path string
	size int
}

// overlay is the glass over the icon that would become a stack.
// It exists only during a drag and is invisible until the drop is allowed.
type overlay struct {
	d      *drag
	hwnd   uintptr
	rect   win.Rect // in screen pixels
	size   int32    // edge of the icon below
	target *d2d.Target
	loader *icon.Loader[overlayKey]
	path   string      // the shortcut the icons are for
	large  *d2d.Bitmap // drawn while it shrinks
	mini   *d2d.Bitmap // drawn in the first cell at the end

	fadeAt   time.Time // zero while the glass is invisible
	shrinkAt time.Time // zero until the large icon is there
}

// newOverlay creates the hidden window and starts to follow the mouse.
func newOverlay(d *drag) (*overlay, error) {
	o := &overlay{d: d, loader: icon.NewLoader[overlayKey](d.m.host, wmOverlayIcons)}
	if err := o.create(); err != nil {
		o.destroy()
		return nil, err
	}
	return o, nil
}

func (o *overlay) create() error {
	m := o.d.m
	var err error
	o.hwnd, err = glass.NewWindow(m.instance, overlayClass, win.WsExLayered|win.WsExToolWindow|win.WsExNoActivate, m.dark, 0, 0, 1, 1)
	if err != nil {
		return err
	}
	overlays[o.hwnd] = o
	if err := win.SetLayeredWindowAttributes(o.hwnd, hiddenAlpha); err != nil {
		return err
	}
	if o.target, err = m.factory.NewTarget(o.hwnd, 1, 1, 96); err != nil {
		return err
	}
	if err := drop.Register(o.hwnd, o.d); err != nil {
		return err
	}
	return win.SetTimer(o.hwnd, followTimer, followMs)
}

// place puts the invisible window over an icon, so it takes the drop at once.
func (o *overlay) place(ic *dragIcon) {
	o.size = ic.rect.Right - ic.rect.Left
	n := swellEnd(o.size, true)
	o.rect = win.Rect{Left: ic.rect.Left - n, Top: ic.rect.Top - n, Right: ic.rect.Right + n, Bottom: ic.rect.Bottom + n}
	edge := o.size + 2*n
	if err := win.SetWindowPos(o.hwnd, o.d.m.zDesktop(), o.rect.Left, o.rect.Top, edge, edge, win.SwpNoActivate|win.SwpShowWindow); err != nil {
		log.Printf("drag overlay place: %v", err)
	}
	if err := o.target.Resize(uint32(edge), uint32(edge)); err != nil {
		log.Printf("drag overlay resize: %v", err)
	}
	o.redraw()
}

// fadeIn shows the glass and lets the icon at path shrink into it.
func (o *overlay) fadeIn(path string) {
	if !o.fadeAt.IsZero() {
		return
	}
	o.path, o.fadeAt = path, time.Now()
	cell := grid(o.size)[0]
	o.loader.Add(overlayKey{path, int(o.size)}, path, int(o.size))
	o.loader.Add(overlayKey{path, int(cell.Right - cell.Left)}, path, int(cell.Right-cell.Left))
	o.loader.Run()
	o.animate()
}

// animate starts the frames, or shows the end when animations are off.
func (o *overlay) animate() {
	if win.AnimationsEnabled() {
		err := win.SetTimer(o.hwnd, fadeTimer, slideFrameMs)
		if err == nil {
			return
		}
		log.Printf("drag overlay timer: %v", err)
	}
	o.fadeAt = time.Now().Add(-fadeDuration)
	if !o.shrinkAt.IsZero() {
		o.shrinkAt = time.Now().Add(-shrinkDuration)
	}
	o.frame()
}

// frame shows the glass and the icon by the real time passed.
func (o *overlay) frame() {
	fade, shrink := share(o.fadeAt, fadeDuration), share(o.shrinkAt, shrinkDuration)
	if fade >= 1 && (shrink >= 1 || o.shrinkAt.IsZero()) {
		win.KillTimer(o.hwnd, fadeTimer)
	}
	o.redraw()
	o.setAlpha(byte(ease(hiddenAlpha, 255, fade)))
}

// share is the part of d that passed since start, 0 for a zero start.
func share(start time.Time, d time.Duration) float64 {
	if start.IsZero() {
		return 0
	}
	return min(float64(time.Since(start))/float64(d), 1)
}

func (o *overlay) setAlpha(a byte) {
	if err := win.SetLayeredWindowAttributes(o.hwnd, a); err != nil {
		log.Printf("drag overlay opacity: %v", err)
	}
}

func (o *overlay) redraw() {
	win.InvalidateRect(o.hwnd)
	win.UpdateWindow(o.hwnd)
}

// iconsLoaded keeps the icons of the shortcut below, others came too late.
func (o *overlay) iconsLoaded() {
	for _, r := range o.loader.Take() {
		if r.Key.path != o.path || o.fadeAt.IsZero() {
			continue
		}
		if r.Err != nil {
			log.Printf("drag overlay icon: %v", r.Err)
			continue
		}
		b, err := o.target.NewBitmap(r.Img.W, r.Img.H, r.Img.Pix)
		if err != nil {
			log.Printf("drag overlay icon: %v", err)
			continue
		}
		if r.Key.size == int(o.size) {
			o.large.Release()
			o.large, o.shrinkAt = b, time.Now()
		} else {
			o.mini.Release()
			o.mini = b
		}
		o.animate()
	}
}

func (o *overlay) paint() {
	var ps win.PaintStruct
	win.BeginPaint(o.hwnd, &ps)
	defer win.EndPaint(o.hwnd, &ps)
	if o.target == nil {
		return
	}
	o.target.BeginDraw()
	o.draw(share(o.shrinkAt, shrinkDuration))
	if err := o.target.EndDraw(); err != nil {
		log.Printf("drag overlay paint: %v", err)
	}
}

// draw draws the glass with the icon at progress p of its way into the cell.
func (o *overlay) draw(p float64) {
	o.target.Clear(o.d.m.tints().over)
	b := o.large
	if p >= 1 && o.mini != nil {
		b = o.mini
	}
	if b != nil {
		o.target.DrawBitmap(b, shrinkRect(o.size, p), 1)
	}
}

// shrinkRect is where the icon is drawn at progress p from 0 to 1.
// It begins on the desktop icon and ends in the first cell of the glass.
func shrinkRect(size int32, p float64) d2d.RectF {
	n := swellEnd(size, true)
	cell := grid(size)[0]
	k := float64(size+2*n) / float64(size)
	e := easeShare(p)
	at := func(from, to float64) float32 { return float32(from + (to-from)*e) }
	return d2d.RectF{
		Left: at(float64(n), float64(cell.Left)*k), Top: at(float64(n), float64(cell.Top)*k),
		Right: at(float64(n+size), float64(cell.Right)*k), Bottom: at(float64(n+size), float64(cell.Bottom)*k),
	}
}

// hide makes the window ready for the next icon.
func (o *overlay) hide() {
	win.KillTimer(o.hwnd, fadeTimer)
	win.ShowWindow(o.hwnd, win.SwHide)
	o.setAlpha(hiddenAlpha)
	o.fadeAt, o.shrinkAt, o.path = time.Time{}, time.Time{}, ""
	o.freeIcons()
}

func (o *overlay) freeIcons() {
	o.large.Release()
	o.mini.Release()
	o.large, o.mini = nil, nil
}

// stopFollowing ends the drag after a moment, in case no drop comes.
func (o *overlay) stopFollowing() {
	win.KillTimer(o.hwnd, followTimer)
	if err := win.SetTimer(o.hwnd, endTimer, endMs); err != nil {
		log.Printf("drag overlay timer: %v", err)
	}
}

func (o *overlay) destroy() {
	o.freeIcons()
	o.target.Release()
	o.target = nil
	if o.hwnd == 0 {
		return
	}
	drop.Revoke(o.hwnd)
	delete(overlays, o.hwnd)
	if err := win.DestroyWindow(o.hwnd); err != nil {
		log.Printf("drag overlay destroy: %v", err)
	}
	o.hwnd = 0
}

func overlayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	o := overlays[hwnd]
	if o == nil {
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	switch uint32(msg) {
	case win.WmEraseBkgnd:
		return 1
	case win.WmPaint:
		o.paint()
		return 0
	case win.WmNcActivate:
		// always drawn as active, else the acrylic goes with the focus.
		return win.DefWindowProc(hwnd, msg, 1, lParam)
	case win.WmMouseActivate:
		return win.MaNoActivate
	case win.WmDpiChanged:
		// its size comes from the icon below.
		return 0
	case win.WmTimer:
		switch wParam {
		case followTimer:
			o.d.step()
		case fadeTimer:
			o.frame()
		case endTimer:
			o.d.m.endDrag()
		}
		return 0
	case wmDropped:
		o.d.create()
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
