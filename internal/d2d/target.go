package d2d

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Target draws into a window with one reusable solid brush.
type Target struct {
	o     *object
	brush *object
}

// Release frees the brush and the target.
func (t *Target) Release() {
	if t != nil {
		t.brush.release()
		t.o.release()
	}
}

// BeginDraw starts a frame.
func (t *Target) BeginDraw() {
	_, _, _ = syscall.SyscallN(t.o.vtbl[targetBeginDraw], uintptr(unsafe.Pointer(t.o)))
}

// EndDraw shows the frame.
func (t *Target) EndDraw() error {
	hr, _, _ := syscall.SyscallN(t.o.vtbl[targetEndDraw], uintptr(unsafe.Pointer(t.o)), 0, 0)
	return check("EndDraw", hr)
}

// Clear fills the whole target with a color; transparent lets the dwm backdrop show.
func (t *Target) Clear(c ColorF) {
	_, _, _ = syscall.SyscallN(t.o.vtbl[targetClear], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(&c)))
}

// FillRect fills a rectangle.
func (t *Target) FillRect(r RectF, c ColorF) {
	t.setColor(c)
	_, _, _ = syscall.SyscallN(t.o.vtbl[targetFillRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(t.brush)))
}

// FillRoundedRect fills a rectangle with round corners.
func (t *Target) FillRoundedRect(r RectF, radius float32, c ColorF) {
	t.setColor(c)
	rr := roundedRect{Rect: r, RadiusX: radius, RadiusY: radius}
	_, _, _ = syscall.SyscallN(t.o.vtbl[targetFillRoundedRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&rr)), uintptr(unsafe.Pointer(t.brush)))
}

// DrawText draws one line of text inside a rectangle.
func (t *Target) DrawText(s string, f *TextFormat, r RectF, c ColorF) error {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return err
	}
	t.setColor(c)
	_, _, _ = syscall.SyscallN(t.o.vtbl[targetDrawText], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(f.o)),
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(t.brush)), 0, 0)
	return nil
}

// setColor changes the color of the shared brush.
func (t *Target) setColor(c ColorF) {
	_, _, _ = syscall.SyscallN(t.brush.vtbl[brushSetColor], uintptr(unsafe.Pointer(t.brush)), uintptr(unsafe.Pointer(&c)))
}
