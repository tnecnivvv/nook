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

// Canvas is a target that draws into a bitmap for the target it was made from, which can draw that bitmap again and again.
type Canvas struct {
	*Target
	Bitmap *Bitmap
}

// NewCanvas creates an empty canvas of w x h pixels with the dpi of t; the brushes and bitmaps of t work on it too.
func (t *Target) NewCanvas(w, h uint32) (*Canvas, error) {
	s := sizeU{Width: w, Height: h}
	var o *com.Object
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[targetCreateCompatibleTarget], uintptr(unsafe.Pointer(t.o)), 0, uintptr(unsafe.Pointer(&s)), 0, 0, uintptr(unsafe.Pointer(&o)))
	if err := com.Check("CreateCompatibleRenderTarget", hr); err != nil {
		return nil, err
	}
	ct, err := newTarget(o)
	if err != nil {
		return nil, err
	}
	var b *com.Object
	hr, _, _ = syscall.SyscallN(o.Vtbl[bitmapTargetGetBitmap], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&b)))
	if err := com.Check("GetBitmap", hr); err != nil {
		ct.Release()
		return nil, err
	}
	c := &Canvas{Target: ct, Bitmap: &Bitmap{o: b, W: int(w), H: int(h)}}
	c.BeginDraw()
	c.Clear(ColorF{})
	if err := c.EndDraw(); err != nil {
		c.Release()
		return nil, err
	}
	return c, nil
}

// Release frees the canvas and its bitmap.
func (c *Canvas) Release() {
	if c != nil {
		c.Bitmap.Release()
		c.Target.Release()
	}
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
