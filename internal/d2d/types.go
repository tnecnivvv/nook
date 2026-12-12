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

// bitmapProperties is D2D1_BITMAP_PROPERTIES.
type bitmapProperties struct {
	Format     uint32
	AlphaMode  uint32
	DpiX, DpiY float32
}

// sizeU is D2D1_SIZE_U.
type sizeU struct{ Width, Height uint32 }

// rectL is the win32 RECT.
type rectL struct{ Left, Top, Right, Bottom int32 }

// trimming is DWRITE_TRIMMING.
type trimming struct {
	Granularity    uint32
	Delimiter      uint32
	DelimiterCount uint32
}

// matrix is D2D1_MATRIX_3X2_F.
type matrix struct{ M11, M12, M21, M22, DX, DY float32 }

// gradientStop is D2D1_GRADIENT_STOP.
type gradientStop struct {
	Position float32
	Color    ColorF
}

// linearGradientProperties is D2D1_LINEAR_GRADIENT_BRUSH_PROPERTIES.
type linearGradientProperties struct{ StartX, StartY, EndX, EndY float32 }

// textMetrics is DWRITE_TEXT_METRICS.
type textMetrics struct {
	Left, Top, Width, WidthTrailing, Height float32
	LayoutWidth, LayoutHeight               float32
	MaxBidiDepth, LineCount                 uint32
}

// hitTestMetrics is DWRITE_HIT_TEST_METRICS.
type hitTestMetrics struct {
	Position, Length         uint32
	Left, Top, Width, Height float32
	BidiLevel                uint32
	IsText, IsTrimmed        int32
}

const (
	targetSoftware       = 1
	formatB8G8R8A8       = 87
	alphaPremultiplied   = 1
	textAntialiasGray    = 2
	antialiasAliased     = 1
	fontStretchNormal    = 5
	textAlignCenter      = 2
	paragraphAlignCenter = 2
	wordWrapNone         = 1
	trimmingCharacter    = 1
	interpolationLinear  = 1
	measureGDIClassic    = 1
)

// vtable indexes, counted from IUnknown::QueryInterface as 0.
const (
	factoryCreateHwndRenderTarget = 14
	factoryCreateDCRenderTarget   = 16

	targetCreateBitmap                 = 4
	targetCreateSolidColorBrush        = 8
	targetCreateGradientStopCollection = 9
	targetCreateLinearGradientBrush    = 10
	targetCreateCompatibleTarget       = 12
	targetFillRectangle                = 17
	targetDrawRoundedRectangle         = 18
	targetFillRoundedRectangle         = 19
	targetDrawBitmap                   = 26
	targetDrawText                     = 27
	targetDrawTextLayout               = 28
	targetSetTransform                 = 30
	targetSetTextAntialiasMode         = 34
	targetPushAxisAlignedClip          = 45
	targetPopAxisAlignedClip           = 46
	targetClear                        = 47
	targetBeginDraw                    = 48
	targetEndDraw                      = 49
	bitmapTargetGetBitmap              = 57
	dcTargetBindDC                     = 57
	hwndTargetResize                   = 58

	bitmapGetPixelSize = 5

	brushSetOpacity     = 4
	brushSetColor       = 8
	linearSetStartPoint = 8
	linearSetEndPoint   = 9

	writeCreateTextFormat           = 15
	writeCreateTextLayout           = 18
	writeCreateEllipsisTrimmingSign = 20

	formatSetTextAlignment      = 3
	formatSetParagraphAlignment = 4
	formatSetWordWrapping       = 5
	formatSetTrimming           = 9

	layoutGetMetrics          = 60
	layoutDetermineMinWidth   = 63
	layoutHitTestPoint        = 64
	layoutHitTestTextPosition = 65
)
