package d2d

import (
	"math"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// TextFormat is a font family and size with its line layout and the measuring mode DrawText uses for it.
type TextFormat struct {
	o       *com.Object
	measure uintptr
}

// NewTextFormat creates a regular, unwrapped, vertically centered text format with size in dip.
func (w *WriteFactory) NewTextFormat(family string, size float32) (*TextFormat, error) {
	o, err := w.newFormat(family, size)
	if err != nil {
		return nil, err
	}
	_, _, _ = syscall.SyscallN(o.Vtbl[formatSetParagraphAlignment], uintptr(unsafe.Pointer(o)), paragraphAlignCenter)
	_, _, _ = syscall.SyscallN(o.Vtbl[formatSetWordWrapping], uintptr(unsafe.Pointer(o)), wordWrapNone)
	return &TextFormat{o: o}, nil
}

// NewLabelFormat creates a regular, horizontally centered text format with size in dip that wraps lines, ends text that does not fit with an ellipsis and measures like gdi.
func (w *WriteFactory) NewLabelFormat(family string, size float32) (*TextFormat, error) {
	o, err := w.newFormat(family, size)
	if err != nil {
		return nil, err
	}
	_, _, _ = syscall.SyscallN(o.Vtbl[formatSetTextAlignment], uintptr(unsafe.Pointer(o)), textAlignCenter)
	var sign *com.Object
	hr, _, _ := syscall.SyscallN(w.o.Vtbl[writeCreateEllipsisTrimmingSign], uintptr(unsafe.Pointer(w.o)),
		uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&sign)))
	if err := com.Check("CreateEllipsisTrimmingSign", hr); err != nil {
		o.Release()
		return nil, err
	}
	// the format keeps its own reference to the sign.
	defer sign.Release()
	tr := trimming{Granularity: trimmingCharacter}
	hr, _, _ = syscall.SyscallN(o.Vtbl[formatSetTrimming], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&tr)), uintptr(unsafe.Pointer(sign)))
	if err := com.Check("SetTrimming", hr); err != nil {
		o.Release()
		return nil, err
	}
	// gdi measuring puts the stems on whole pixels like the names of desktop icons, so they stay sharp and fully white in grayscale.
	return &TextFormat{o: o, measure: measureGDIClassic}, nil
}

// newFormat creates a regular text format with size in dip and the default layout: wrapped, left aligned, top.
func (w *WriteFactory) newFormat(family string, size float32) (*com.Object, error) {
	fam, err := windows.UTF16PtrFromString(family)
	if err != nil {
		return nil, err
	}
	locale, err := windows.UTF16PtrFromString("en-us")
	if err != nil {
		return nil, err
	}
	var o *com.Object
	// the size is the 7th argument and goes on the stack as raw float bits.
	hr, _, _ := syscall.SyscallN(w.o.Vtbl[writeCreateTextFormat], uintptr(unsafe.Pointer(w.o)),
		uintptr(unsafe.Pointer(fam)), 0, fontWeightNormal, 0, fontStretchNormal,
		uintptr(math.Float32bits(size)), uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateTextFormat", hr); err != nil {
		return nil, err
	}
	return o, nil
}

// Release frees the text format.
func (f *TextFormat) Release() {
	if f != nil {
		f.o.Release()
	}
}
