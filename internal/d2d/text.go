package d2d

import (
	"math"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// font weights of directwrite.
const (
	Regular  = 400
	Semibold = 600
)

// Format describes a text format: font, alignment, wrapping and what happens to text that does not fit.
type Format struct {
	Family   string
	Size     float32 // in dip
	Weight   int
	Center   bool // centered horizontally, else from the left
	Middle   bool // centered vertically, else from the top
	Wrap     bool // wrapped at word ends, else one line
	Ellipsis bool // text that does not fit ends with an ellipsis
	GDI      bool // measured like gdi, which puts the stems on whole pixels like the names of desktop icons
}

// TextFormat is a font with its line layout and the measuring mode DrawText uses for it.
type TextFormat struct {
	o       *com.Object
	measure uintptr
}

// NewFormat creates a text format.
func (w *WriteFactory) NewFormat(f Format) (*TextFormat, error) {
	fam, err := windows.UTF16PtrFromString(f.Family)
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
		uintptr(unsafe.Pointer(fam)), 0, uintptr(f.Weight), 0, fontStretchNormal,
		uintptr(math.Float32bits(f.Size)), uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateTextFormat", hr); err != nil {
		return nil, err
	}
	if f.Center {
		_, _, _ = syscall.SyscallN(o.Vtbl[formatSetTextAlignment], uintptr(unsafe.Pointer(o)), textAlignCenter)
	}
	if f.Middle {
		_, _, _ = syscall.SyscallN(o.Vtbl[formatSetParagraphAlignment], uintptr(unsafe.Pointer(o)), paragraphAlignCenter)
	}
	if !f.Wrap {
		_, _, _ = syscall.SyscallN(o.Vtbl[formatSetWordWrapping], uintptr(unsafe.Pointer(o)), wordWrapNone)
	}
	if f.Ellipsis {
		if err := w.setEllipsis(o); err != nil {
			o.Release()
			return nil, err
		}
	}
	tf := &TextFormat{o: o}
	if f.GDI {
		tf.measure = measureGDIClassic
	}
	return tf, nil
}

// setEllipsis makes a format end text that does not fit with an ellipsis.
func (w *WriteFactory) setEllipsis(o *com.Object) error {
	var sign *com.Object
	hr, _, _ := syscall.SyscallN(w.o.Vtbl[writeCreateEllipsisTrimmingSign], uintptr(unsafe.Pointer(w.o)),
		uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&sign)))
	if err := com.Check("CreateEllipsisTrimmingSign", hr); err != nil {
		return err
	}
	// the format keeps its own reference to the sign.
	defer sign.Release()
	tr := trimming{Granularity: trimmingCharacter}
	hr, _, _ = syscall.SyscallN(o.Vtbl[formatSetTrimming], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&tr)), uintptr(unsafe.Pointer(sign)))
	return com.Check("SetTrimming", hr)
}

// Release frees the text format.
func (f *TextFormat) Release() {
	if f != nil {
		f.o.Release()
	}
}
