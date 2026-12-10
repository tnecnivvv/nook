// Package d2d wraps the direct2d and directwrite calls nook draws with.
package d2d

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// Note: methods are called through the vtable with syscall.SyscallN, which passes float arguments as raw bits; this works only on amd64, where go copies the first four arguments into the float registers too and the rest go on the stack.

var (
	d2d1   = windows.NewLazySystemDLL("d2d1.dll")
	dwrite = windows.NewLazySystemDLL("dwrite.dll")

	procD2D1CreateFactory   = d2d1.NewProc("D2D1CreateFactory")
	procDWriteCreateFactory = dwrite.NewProc("DWriteCreateFactory")

	iidD2D1Factory   = windows.GUID{Data1: 0x06152247, Data2: 0x6f50, Data3: 0x465a, Data4: [8]byte{0x92, 0x45, 0x11, 0x8b, 0xfd, 0x3b, 0x60, 0x07}}
	iidDWriteFactory = windows.GUID{Data1: 0xb859ee5a, Data2: 0xd838, Data3: 0x4b5b, Data4: [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
)

// Factory creates direct2d render targets.
type Factory struct{ o *com.Object }

// NewFactory creates a single threaded direct2d factory.
func NewFactory() (*Factory, error) {
	var o *com.Object
	hr, _, _ := procD2D1CreateFactory.Call(0, uintptr(unsafe.Pointer(&iidD2D1Factory)), 0, uintptr(unsafe.Pointer(&o)))
	if err := com.Check("D2D1CreateFactory", hr); err != nil {
		return nil, err
	}
	return &Factory{o}, nil
}

// Release frees the factory.
func (f *Factory) Release() {
	if f != nil {
		f.o.Release()
	}
}

// NewTarget creates a premultiplied alpha render target for a window of width x height pixels at dpi, drawing in dip.
func (f *Factory) NewTarget(hwnd uintptr, width, height, dpi uint32) (*Target, error) {
	// drawn on the cpu, so the gpu driver never loads into nook for a few small shapes.
	rp := renderTargetProperties{Type: targetSoftware, Format: formatB8G8R8A8, AlphaMode: alphaPremultiplied, DpiX: float32(dpi), DpiY: float32(dpi)}
	hp := hwndRenderTargetProperties{HWnd: hwnd, Width: width, Height: height}
	var o *com.Object
	hr, _, _ := syscall.SyscallN(f.o.Vtbl[factoryCreateHwndRenderTarget], uintptr(unsafe.Pointer(f.o)),
		uintptr(unsafe.Pointer(&rp)), uintptr(unsafe.Pointer(&hp)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateHwndRenderTarget", hr); err != nil {
		return nil, err
	}
	return newTarget(o)
}

// NewDCTarget creates a premultiplied alpha render target at dpi, drawing in dip, that draws into a gdi dc set with BindDC.
func (f *Factory) NewDCTarget(dpi uint32) (*Target, error) {
	rp := renderTargetProperties{Type: targetSoftware, Format: formatB8G8R8A8, AlphaMode: alphaPremultiplied, DpiX: float32(dpi), DpiY: float32(dpi)}
	var o *com.Object
	hr, _, _ := syscall.SyscallN(f.o.Vtbl[factoryCreateDCRenderTarget], uintptr(unsafe.Pointer(f.o)),
		uintptr(unsafe.Pointer(&rp)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateDCRenderTarget", hr); err != nil {
		return nil, err
	}
	return newTarget(o)
}

// newTarget sets grayscale text and creates the shared brush for a new render target.
func newTarget(o *com.Object) (*Target, error) {
	t := &Target{o: o}
	// cleartype needs an opaque background, on glass only grayscale works.
	_, _, _ = syscall.SyscallN(o.Vtbl[targetSetTextAntialiasMode], uintptr(unsafe.Pointer(o)), textAntialiasGray)
	var black = ColorF{A: 1}
	var b *com.Object
	hr, _, _ := syscall.SyscallN(o.Vtbl[targetCreateSolidColorBrush], uintptr(unsafe.Pointer(o)),
		uintptr(unsafe.Pointer(&black)), 0, uintptr(unsafe.Pointer(&b)))
	if err := com.Check("CreateSolidColorBrush", hr); err != nil {
		t.Release()
		return nil, err
	}
	t.brush = b
	return t, nil
}

// WriteFactory creates directwrite text formats.
type WriteFactory struct{ o *com.Object }

// NewWriteFactory creates a shared directwrite factory.
func NewWriteFactory() (*WriteFactory, error) {
	var o *com.Object
	hr, _, _ := procDWriteCreateFactory.Call(0, uintptr(unsafe.Pointer(&iidDWriteFactory)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("DWriteCreateFactory", hr); err != nil {
		return nil, err
	}
	return &WriteFactory{o}, nil
}

// Release frees the factory.
func (w *WriteFactory) Release() {
	if w != nil {
		w.o.Release()
	}
}
