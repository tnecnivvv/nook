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
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procGetObjectW         = gdi32.NewProc("GetObjectW")
)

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

// DeleteObject frees a gdi object such as a bitmap.
func DeleteObject(obj uintptr) {
	_, _, _ = procDeleteObject.Call(obj)
}
