package d2d

import (
	"errors"
	"math"
	"syscall"
	"unsafe"

	"nook/internal/com"
)

// Bitmap is a picture that belongs to the target it was created for; W and H are its size in pixels.
type Bitmap struct {
	o    *com.Object
	W, H int
}

// NewBitmap copies w x h pixels of premultiplied bgra, top row first, into a bitmap for this target.
func (t *Target) NewBitmap(w, h int, pix []byte) (*Bitmap, error) {
	if w <= 0 || h <= 0 || len(pix) < w*h*4 {
		return nil, errors.New("bitmap size does not match its pixels")
	}
	bp := bitmapProperties{Format: formatB8G8R8A8, AlphaMode: alphaPremultiplied, DpiX: 96, DpiY: 96}
	// the size struct goes by value in one register on amd64: width in the low half, height in the high half.
	size := uintptr(uint32(w)) | uintptr(uint32(h))<<32
	var o *com.Object
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[targetCreateBitmap], uintptr(unsafe.Pointer(t.o)), size,
		uintptr(unsafe.Pointer(&pix[0])), uintptr(w*4), uintptr(unsafe.Pointer(&bp)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateBitmap", hr); err != nil {
		return nil, err
	}
	return &Bitmap{o: o, W: w, H: h}, nil
}

// Picture runs draw on an empty target of the same size as t and returns the result as a bitmap for t.
func (t *Target) Picture(draw func(t *Target) error) (*Bitmap, error) {
	var o *com.Object
	// without a size and a format it takes those of t, and the brushes and bitmaps of t work on it too.
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[targetCreateCompatibleTarget], uintptr(unsafe.Pointer(t.o)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateCompatibleRenderTarget", hr); err != nil {
		return nil, err
	}
	pt, err := newTarget(o)
	if err != nil {
		return nil, err
	}
	defer pt.Release()
	pt.BeginDraw()
	pt.Clear(ColorF{})
	err = draw(pt)
	if e := pt.EndDraw(); err == nil {
		err = e
	}
	if err != nil {
		return nil, err
	}
	var b *com.Object
	hr, _, _ = syscall.SyscallN(o.Vtbl[bitmapTargetGetBitmap], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&b)))
	if err := com.Check("GetBitmap", hr); err != nil {
		return nil, err
	}
	var s sizeU
	_, _, _ = syscall.SyscallN(b.Vtbl[bitmapGetPixelSize], uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(&s)))
	return &Bitmap{o: b, W: int(s.Width), H: int(s.Height)}, nil
}

// Release frees the bitmap.
func (b *Bitmap) Release() {
	if b != nil {
		b.o.Release()
	}
}

// DrawBitmap draws the whole bitmap into r, scaled if r has another size, at an opacity from 0 to 1.
func (t *Target) DrawBitmap(b *Bitmap, r RectF, opacity float32) {
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetDrawBitmap], uintptr(unsafe.Pointer(t.o)), uintptr(unsafe.Pointer(b.o)),
		uintptr(unsafe.Pointer(&r)), uintptr(math.Float32bits(opacity)), interpolationLinear, 0)
}
