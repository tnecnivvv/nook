package win

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32 = windows.NewLazySystemDLL("gdi32.dll")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procGetObjectW         = gdi32.NewProc("GetObjectW")
	procGetStockObject     = gdi32.NewProc("GetStockObject")
	procSelectObject       = gdi32.NewProc("SelectObject")
)

// GetStockObject returns a pen, brush or font that windows keeps ready and that is never freed.
func GetStockObject(id int32) uintptr {
	r, _, _ := procGetStockObject.Call(uintptr(id))
	return r
}

// BitmapSize returns the width and height of a bitmap in pixels.
func BitmapSize(bmp uintptr) (int, int, error) {
	var b bitmap
	if r, _, _ := procGetObjectW.Call(bmp, unsafe.Sizeof(b), uintptr(unsafe.Pointer(&b))); r == 0 {
		return 0, 0, errors.New("GetObject failed")
	}
	h := int(b.Height)
	if h < 0 {
		h = -h
	}
	return int(b.Width), h, nil
}

// BitmapPixels copies a bitmap as 32 bit bgra, top row first, into pix, which holds width * height * 4 bytes.
func BitmapPixels(bmp uintptr, width, height int, pix []byte) error {
	if len(pix) < width*height*4 {
		return errors.New("pixel buffer too small")
	}
	dc, _, err := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return err
	}
	defer func() { _, _, _ = procDeleteDC.Call(dc) }()
	// a negative height asks for the rows from top to bottom.
	bi := bitmapInfo{Width: int32(width), Height: -int32(height), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Offsetof(bi.Colors))
	r, _, _ := procGetDIBits.Call(dc, bmp, 0, uintptr(height), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if int(r) != height {
		return fmt.Errorf("GetDIBits copied %d of %d rows", int(r), height)
	}
	return nil
}

// NewBitmap makes a bitmap of w x h pixels from 32 bit bgra, top row first.
// Free it with [DeleteObject].
func NewBitmap(w, h int, pix []byte) (uintptr, error) {
	if w <= 0 || h <= 0 || len(pix) != w*h*4 {
		return 0, errors.New("pixels do not match the bitmap size")
	}
	bi := bitmapInfo{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Offsetof(bi.Colors))
	var bits unsafe.Pointer
	bmp, _, err := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return 0, err
	}
	copy(unsafe.Slice((*byte)(bits), len(pix)), pix)
	return bmp, nil
}

// DeleteObject frees a gdi object such as a bitmap.
func DeleteObject(obj uintptr) {
	_, _, _ = procDeleteObject.Call(obj)
}

// MemDC is a memory device context with a 32 bit top-down bitmap selected into it.
type MemDC struct {
	DC     uintptr
	bitmap uintptr
	old    uintptr
}

// NewMemDC creates a memory dc with a 32 bit bitmap of w x h pixels to draw into.
func NewMemDC(w, h int32) (*MemDC, error) {
	dc, _, err := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, err
	}
	bi := bitmapInfo{Width: w, Height: -h, Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Offsetof(bi.Colors))
	var bits uintptr
	bmp, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		_, _, _ = procDeleteDC.Call(dc)
		return nil, err
	}
	old, _, _ := procSelectObject.Call(dc, bmp)
	return &MemDC{DC: dc, bitmap: bmp, old: old}, nil
}

// Close frees the bitmap and the dc.
func (m *MemDC) Close() {
	_, _, _ = procSelectObject.Call(m.DC, m.old)
	DeleteObject(m.bitmap)
	_, _, _ = procDeleteDC.Call(m.DC)
}
