// Package icon loads the icons windows shows for files as pixels nook can draw.
package icon

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// siigbfIconOnly asks for the icon without the shortcut arrow.
const siigbfIconOnly = 0x4

// imageFactoryGetImage is the vtable index of IShellItemImageFactory::GetImage.
const imageFactoryGetImage = 3

var iidShellItemImageFactory = windows.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}

// Image is a 32 bit premultiplied bgra bitmap, top row first.
type Image struct {
	W, H  int
	Pix   []byte
	Small bool // windows had no image of the asked size, so this is a smaller one cut out of its frame
}

// Load returns the icon windows shows for path at size x size pixels, or smaller if the file has no image that large, without the shortcut arrow; the thread must have called com.Init.
func Load(path string, size int) (*Image, error) {
	f, err := win.ShellItem(path, &iidShellItemImageFactory)
	if err != nil {
		return nil, err
	}
	defer f.Release()
	// the size struct goes by value in one register on amd64: width in the low half, height in the high half.
	sz := uintptr(uint32(size)) | uintptr(uint32(size))<<32
	var bmp uintptr
	hr, _, _ := syscall.SyscallN(f.Vtbl[imageFactoryGetImage], uintptr(unsafe.Pointer(f)), sz, siigbfIconOnly, uintptr(unsafe.Pointer(&bmp)))
	if err := com.Check("GetImage", hr); err != nil {
		return nil, err
	}
	defer win.DeleteObject(bmp)
	return fromBitmap(bmp)
}
