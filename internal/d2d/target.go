package d2d

import (
	"math"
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

// DrawRoundedRect draws the outline of a rectangle with round corners, width dip wide.
func (t *Target) DrawRoundedRect(r RectF, radius, width float32, c ColorF) {
	t.setColor(c)
	rr := roundedRect{Rect: r, RadiusX: radius, RadiusY: radius}
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetDrawRoundedRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&rr)), uintptr(unsafe.Pointer(t.brush)), uintptr(math.Float32bits(width)), 0)
}

// SetTransform makes everything drawn after it scaled by scale and then moved by dx, dy; scale 1 with no move turns it off.
func (t *Target) SetTransform(scale, dx, dy float32) {
	m := matrix{M11: scale, M22: scale, DX: dx, DY: dy}
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetSetTransform], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(&m)))
}

// PushClip limits drawing to a rectangle, moved by the transform, until PopClip.
func (t *Target) PushClip(r RectF) {
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetPushAxisAlignedClip], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(&r)), antialiasAliased)
}

// PopClip ends the last PushClip.
func (t *Target) PopClip() {
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetPopAxisAlignedClip], uintptr(unsafe.Pointer(t.o)))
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
