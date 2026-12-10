package d2d

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// Target draws into a window with one reusable solid brush.
type Target struct {
	o     *com.Object
	brush *com.Object
}

// Release frees the brush and the target.
func (t *Target) Release() {
	if t != nil {
		t.brush.Release()
		t.o.Release()
	}
}

// BeginDraw starts a frame.
func (t *Target) BeginDraw() {
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetBeginDraw], uintptr(unsafe.Pointer(t.o)))
}

// EndDraw shows the frame.
func (t *Target) EndDraw() error {
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[targetEndDraw], uintptr(unsafe.Pointer(t.o)), 0, 0)
	return com.Check("EndDraw", hr)
}

// Clear fills the whole target with a color; transparent lets the dwm backdrop show.
func (t *Target) Clear(c ColorF) {
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetClear], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(&c)))
}

// FillRect fills a rectangle.
func (t *Target) FillRect(r RectF, c ColorF) {
	t.setColor(c)
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetFillRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(t.brush)))
}

// FillRoundedRect fills a rectangle with round corners.
func (t *Target) FillRoundedRect(r RectF, radius float32, c ColorF) {
	t.setColor(c)
	rr := roundedRect{Rect: r, RadiusX: radius, RadiusY: radius}
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetFillRoundedRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&rr)), uintptr(unsafe.Pointer(t.brush)))
}

// DrawText draws one line of text inside a rectangle.
func (t *Target) DrawText(s string, f *TextFormat, r RectF, c ColorF) error {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return err
	}
	t.setColor(c)
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetDrawText], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(f.o)),
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(t.brush)), 0, f.measure)
	return nil
}

// setColor changes the color of the shared brush.
func (t *Target) setColor(c ColorF) {
	_, _, _ = syscall.SyscallN(t.brush.Vtbl[brushSetColor], uintptr(unsafe.Pointer(t.brush)), uintptr(unsafe.Pointer(&c)))
}

// Resize changes the size of a window render target to width x height pixels.
func (t *Target) Resize(width, height uint32) error {
	s := sizeU{Width: width, Height: height}
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[hwndTargetResize], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(&s)))
	return com.Check("Resize", hr)
}

// BindDC points a target from NewDCTarget at the first width x height pixels of a gdi dc.
func (t *Target) BindDC(dc uintptr, width, height int32) error {
	r := rectL{Right: width, Bottom: height}
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[dcTargetBindDC], uintptr(unsafe.Pointer(t.o)), dc, uintptr(unsafe.Pointer(&r)))
	return com.Check("BindDC", hr)
}
