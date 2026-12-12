package d2d

import (
	"math"
	"syscall"
	"unsafe"

	"nook/internal/com"
)

// Gradient is a brush that runs from a top color to a bottom color; it belongs to the target it was created for.
type Gradient struct{ brush, stops *com.Object }

// NewGradient creates a gradient from top to bottom for this target.
func (t *Target) NewGradient(top, bottom ColorF) (*Gradient, error) {
	stops := [2]gradientStop{{Position: 0, Color: top}, {Position: 1, Color: bottom}}
	g := &Gradient{}
	hr, _, _ := syscall.SyscallN(t.o.Vtbl[targetCreateGradientStopCollection], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&stops[0])), uintptr(len(stops)), 0, 0, uintptr(unsafe.Pointer(&g.stops)))
	if err := com.Check("CreateGradientStopCollection", hr); err != nil {
		return nil, err
	}
	// the points are set again for every rectangle the gradient fills.
	props := linearGradientProperties{EndY: 1}
	hr, _, _ = syscall.SyscallN(t.o.Vtbl[targetCreateLinearGradientBrush], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&props)), 0, uintptr(unsafe.Pointer(g.stops)), uintptr(unsafe.Pointer(&g.brush)))
	if err := com.Check("CreateLinearGradientBrush", hr); err != nil {
		g.Release()
		return nil, err
	}
	return g, nil
}

// Release frees the brush and its stops.
func (g *Gradient) Release() {
	if g != nil {
		g.brush.Release()
		g.stops.Release()
	}
}

// FillRoundedRectGradient fills a rectangle with round corners with the gradient running from its top to its bottom edge, at an opacity from 0 to 1.
func (t *Target) FillRoundedRectGradient(r RectF, radius float32, g *Gradient, opacity float32) {
	b := g.brush
	_, _, _ = syscall.SyscallN(b.Vtbl[linearSetStartPoint], uintptr(unsafe.Pointer(b)), point(r.Left, r.Top))
	_, _, _ = syscall.SyscallN(b.Vtbl[linearSetEndPoint], uintptr(unsafe.Pointer(b)), point(r.Left, r.Bottom))
	_, _, _ = syscall.SyscallN(b.Vtbl[brushSetOpacity], uintptr(unsafe.Pointer(b)), uintptr(math.Float32bits(opacity)))
	rr := roundedRect{Rect: r, RadiusX: radius, RadiusY: radius}
	_, _, _ = syscall.SyscallN(t.o.Vtbl[targetFillRoundedRectangle], uintptr(unsafe.Pointer(t.o)),
		uintptr(unsafe.Pointer(&rr)), uintptr(unsafe.Pointer(b)))
}
