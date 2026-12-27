package drop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/icon"
	"nook/internal/win"
)

const (
	helperInitFromBitmap = 3 // vtable slot of IDragSourceHelper

	colorNone = 0xFFFFFFFF // CLR_NONE, the picture has its own alpha
)

var iidDragSourceHelper = windows.GUID{Data1: 0xde5bf786, Data2: 0x477a, Data3: 0x11d2, Data4: [8]byte{0x83, 0x9d, 0x00, 0xc0, 0x4f, 0xd9, 0x18, 0xd0}}

// Picture is the icon that windows draws at the mouse during a drag.
type Picture struct {
	size int
	pix  []byte    // premultiplied bgra, top row first
	at   win.Point // the pixel under the mouse
}

// NewPicture scales an icon to size x size pixels; at is the pixel to hold.
func NewPicture(img *icon.Image, size int, at win.Point) *Picture {
	return &Picture{size: size, pix: scale(img, size), at: at}
}

// dragImage is SHDRAGIMAGE.
type dragImage struct {
	w, h   int32
	at     win.Point
	bitmap uintptr
	key    uint32
}

// hang gives the picture to windows together with the dragged data.
func (p *Picture) hang(data *com.Object) error {
	h, err := com.Create(&clsidDragDropHelper, &iidDragSourceHelper)
	if err != nil {
		return err
	}
	defer h.Release()
	bmp, err := win.NewBitmap(p.size, p.size, p.pix)
	if err != nil {
		return err
	}
	img := dragImage{w: int32(p.size), h: int32(p.size), at: p.at, bitmap: bmp, key: colorNone}
	hr, _, _ := syscall.SyscallN(h.Vtbl[helperInitFromBitmap], uintptr(unsafe.Pointer(h)), uintptr(unsafe.Pointer(&img)), uintptr(unsafe.Pointer(data)))
	// the helper frees the bitmap only when it took it.
	if err := com.Check("InitializeFromBitmap", hr); err != nil {
		win.DeleteObject(bmp)
		return err
	}
	return nil
}

// scale returns the pixels of img at size x size, blended between neighbors.
func scale(img *icon.Image, size int) []byte {
	out := make([]byte, size*size*4)
	for y := range size {
		y0, y1, fy := between(y, size, img.H)
		for x := range size {
			x0, x1, fx := between(x, size, img.W)
			for c := range 4 {
				px := func(x, y int) float32 { return float32(img.Pix[(y*img.W+x)*4+c]) }
				top := px(x0, y0)*(1-fx) + px(x1, y0)*fx
				bottom := px(x0, y1)*(1-fx) + px(x1, y1)*fx
				out[(y*size+x)*4+c] = byte(top*(1-fy) + bottom*fy + 0.5)
			}
		}
	}
	return out
}

// between returns the two of n pixels that pixel i of size lies between.
// The share of the second one is f.
func between(i, size, n int) (a, b int, f float32) {
	v := max((float32(i)+0.5)*float32(n)/float32(size)-0.5, 0)
	a = min(int(v), n-1)
	return a, min(a+1, n-1), v - float32(a)
}
