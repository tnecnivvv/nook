package d2d

import (
	"math"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TextFormat is a font family and size for single line text.
type TextFormat struct{ o *object }

// NewTextFormat creates a regular, unwrapped, vertically centered text format with size in dip.
func (w *WriteFactory) NewTextFormat(family string, size float32) (*TextFormat, error) {
	fam, err := windows.UTF16PtrFromString(family)
	if err != nil {
		return nil, err
	}
	locale, err := windows.UTF16PtrFromString("en-us")
	if err != nil {
		return nil, err
	}
	var o *object
	// the size is the 7th argument and goes on the stack as raw float bits.
	hr, _, _ := syscall.SyscallN(w.o.vtbl[writeCreateTextFormat], uintptr(unsafe.Pointer(w.o)),
		uintptr(unsafe.Pointer(fam)), 0, fontWeightNormal, 0, fontStretchNormal,
		uintptr(math.Float32bits(size)), uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(&o)))
	if err := check("CreateTextFormat", hr); err != nil {
		return nil, err
	}
	_, _, _ = syscall.SyscallN(o.vtbl[formatSetParagraphAlignment], uintptr(unsafe.Pointer(o)), paragraphAlignCenter)
	_, _, _ = syscall.SyscallN(o.vtbl[formatSetWordWrapping], uintptr(unsafe.Pointer(o)), wordWrapNone)
	return &TextFormat{o}, nil
}

// Release frees the text format.
func (f *TextFormat) Release() {
	if f != nil {
		f.o.release()
	}
}
