package d2d

// ColorF is a color with straight alpha, every channel from 0 to 1.
type ColorF struct{ R, G, B, A float32 }

// RectF is a rectangle in dip.
type RectF struct{ Left, Top, Right, Bottom float32 }

// roundedRect is D2D1_ROUNDED_RECT.
type roundedRect struct {
	Rect             RectF
	RadiusX, RadiusY float32
}

// renderTargetProperties is D2D1_RENDER_TARGET_PROPERTIES.
type renderTargetProperties struct {
	Type       uint32
	Format     uint32
	AlphaMode  uint32
	DpiX, DpiY float32
	Usage      uint32
	MinLevel   uint32
}

// hwndRenderTargetProperties is D2D1_HWND_RENDER_TARGET_PROPERTIES.
type hwndRenderTargetProperties struct {
	HWnd           uintptr
	Width, Height  uint32
	PresentOptions uint32
}

const (
	targetSoftware       = 1
	formatB8G8R8A8       = 87
	alphaPremultiplied   = 1
	textAntialiasGray    = 2
	fontWeightNormal     = 400
	fontStretchNormal    = 5
	paragraphAlignCenter = 2
	wordWrapNone         = 1
)

// vtable indexes, counted from IUnknown::QueryInterface as 0.
const (
	factoryCreateHwndRenderTarget = 14

	targetCreateSolidColorBrush = 8
	targetFillRectangle         = 17
	targetFillRoundedRectangle  = 19
	targetDrawText              = 27
	targetSetTextAntialiasMode  = 34
	targetClear                 = 47
	targetBeginDraw             = 48
	targetEndDraw               = 49

	brushSetColor = 8

	writeCreateTextFormat = 15

	formatSetParagraphAlignment = 4
	formatSetWordWrapping       = 5
)
