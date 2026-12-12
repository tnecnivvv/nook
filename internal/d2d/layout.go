package d2d

import (
	"math"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// TextLayout is a text laid out in a format and a box, for measuring it, finding caret places in it and drawing it.
type TextLayout struct{ o *com.Object }

// TextMetrics is the size of a laid out text.
type TextMetrics struct {
	Width, Height float32 // of the widest line and of all lines, in dip
	Lines         int
}

// NewTextLayout lays out s in format f inside a box of width x height dip.
func (w *WriteFactory) NewTextLayout(s string, f *TextFormat, width, height float32) (*TextLayout, error) {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return nil, err
	}
	var o *com.Object
	// width and height are the 5th and 6th argument and go on the stack as raw float bits.
	hr, _, _ := syscall.SyscallN(w.o.Vtbl[writeCreateTextLayout], uintptr(unsafe.Pointer(w.o)),
		uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(f.o)),
		uintptr(math.Float32bits(width)), uintptr(math.Float32bits(height)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateTextLayout", hr); err != nil {
		return nil, err
	}
	return &TextLayout{o}, nil
}

// Release frees the layout.
func (l *TextLayout) Release() {
	if l != nil {
		l.o.Release()
	}
}

// Metrics returns the size of the laid out text.
func (l *TextLayout) Metrics() (TextMetrics, error) {
	var m textMetrics
	hr, _, _ := syscall.SyscallN(l.o.Vtbl[layoutGetMetrics], uintptr(unsafe.Pointer(l.o)), uintptr(unsafe.Pointer(&m)))
	if err := com.Check("GetMetrics", hr); err != nil {
		return TextMetrics{}, err
	}
	return TextMetrics{Width: m.Width, Height: m.Height, Lines: int(m.LineCount)}, nil
}

// MinWidth returns the narrowest box width in dip that breaks no word apart, which is the width of the widest word.
func (l *TextLayout) MinWidth() (float32, error) {
	var w float32
	hr, _, _ := syscall.SyscallN(l.o.Vtbl[layoutDetermineMinWidth], uintptr(unsafe.Pointer(l.o)), uintptr(unsafe.Pointer(&w)))
	return w, com.Check("DetermineMinWidth", hr)
}

// PosAt returns the caret place nearest to a point in the box, as an index into the utf16 text.
func (l *TextLayout) PosAt(x, y float32) int {
	var trailing, inside int32
	var m hitTestMetrics
	_, _, _ = syscall.SyscallN(l.o.Vtbl[layoutHitTestPoint], uintptr(unsafe.Pointer(l.o)),
		uintptr(math.Float32bits(x)), uintptr(math.Float32bits(y)),
		uintptr(unsafe.Pointer(&trailing)), uintptr(unsafe.Pointer(&inside)), uintptr(unsafe.Pointer(&m)))
	if trailing != 0 {
		return int(m.Position + m.Length)
	}
	return int(m.Position)
}

// XOf returns the x in the box of the caret before utf16 index i.
func (l *TextLayout) XOf(i int) float32 {
	var x, y float32
	var m hitTestMetrics
	_, _, _ = syscall.SyscallN(l.o.Vtbl[layoutHitTestTextPosition], uintptr(unsafe.Pointer(l.o)), uintptr(i), 0,
		uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)), uintptr(unsafe.Pointer(&m)))
	return x
}

// DrawTextLayout draws a layout with the top left of its box at x, y.
func (t *Target) DrawTextLayout(l *TextLayout, x, y float32, c ColorF) {
	t.setColor(c)
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetDrawTextLayout], uintptr(unsafe.Pointer(t.o)), point(x, y),
		uintptr(unsafe.Pointer(l.o)), uintptr(unsafe.Pointer(t.brush)), 0)
}

// point packs a D2D1_POINT_2F into one register, which is how amd64 passes an 8 byte struct by value.
func point(x, y float32) uintptr {
	return uintptr(math.Float32bits(x)) | uintptr(math.Float32bits(y))<<32
}
