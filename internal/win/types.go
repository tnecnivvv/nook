// Package win holds the win32 bindings nook needs that golang.org/x/sys/windows does not cover.
package win

import "golang.org/x/sys/windows"

// window styles, messages and flags, named like the windows sdk without underscores.
const (
	WsPopup        = 0x80000000
	WsExToolWindow = 0x00000080

	WmDestroy       = 0x0002
	WmClose         = 0x0010
	WmQuit          = 0x0012
	WmSettingChange = 0x001A
	WmContextMenu   = 0x007B
	WmDisplayChange = 0x007E
	WmDpiChanged    = 0x02E0
	WmUser          = 0x0400
	WmApp           = 0x8000

	NimAdd        = 0x0
	NimModify     = 0x1
	NimDelete     = 0x2
	NimSetVersion = 0x4

	NifMessage = 0x01
	NifIcon    = 0x02
	NifTip     = 0x04
	NifInfo    = 0x10
	NifShowTip = 0x80

	NotifyIconVersion4 = 4
	NinSelect          = WmUser
	NinKeySelect       = WmUser | 1

	LimSmall = 0
)

// Point is the win32 POINT.
type Point struct{ X, Y int32 }

// Msg is the win32 MSG.
type Msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      Point
	Private uint32
}

// WndClassEx is the win32 WNDCLASSEXW.
type WndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

// NotifyIconData is the win32 NOTIFYICONDATAW; Version shares its slot with the balloon timeout.
type NotifyIconData struct {
	Size            uint32
	HWnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUIDItem        windows.GUID
	BalloonIcon     uintptr
}

// constants for the tray menu popup.
const (
	WsExTopmost = 0x00000008
	WsExLayered = 0x00080000

	WmActivate    = 0x0006
	WmPaint       = 0x000F
	WmEraseBkgnd  = 0x0014
	WmKeyDown     = 0x0100
	WmChar        = 0x0102
	WmTimer       = 0x0113
	WmMouseMove   = 0x0200
	WmLButtonDown = 0x0201
	WmLButtonUp   = 0x0202
	WmRButtonDown = 0x0204
	WmRButtonUp   = 0x0205
	WmMouseWheel  = 0x020A
	WmMouseLeave  = 0x02A3

	WaInactive = 0

	VkBack    = 0x08
	VkTab     = 0x09
	VkReturn  = 0x0D
	VkShift   = 0x10
	VkControl = 0x11
	VkEscape  = 0x1B
	VkSpace   = 0x20
	VkEnd     = 0x23
	VkHome    = 0x24
	VkLeft    = 0x25
	VkUp      = 0x26
	VkRight   = 0x27
	VkDown    = 0x28
	VkDelete  = 0x2E
	VkF2      = 0x71

	SwShow = 5

	SwpNoSize     = 0x0001
	SwpNoZOrder   = 0x0004
	SwpNoActivate = 0x0010

	LwaAlpha   = 0x2
	TmeLeave   = 0x2
	BlackBrush = 4

	SpiGetClientAreaAnimation = 0x1042
	MonitorDefaultToNearest   = 2
	MdtEffectiveDpi           = 0
	IdcArrow                  = 32512

	DwmwaTransitionsForceDisabled = 3
	DwmwaUseImmersiveDarkMode     = 20
	DwmwaWindowCornerPreference   = 33
	DwmwaSystemBackdropType       = 38
	DwmwcpDoNotRound              = 1
	DwmwcpRound                   = 2
	DwmsbtTransientWindow         = 3
)

// constants for the desktop tiles.
const (
	WsExTransparent = 0x00000020
	gwlExStyle      = ^uintptr(19) // GWL_EXSTYLE, -20
	WsExNoActivate  = 0x08000000

	WmMouseActivate     = 0x0021
	WmWindowPosChanging = 0x0046
	WmNcHitTest         = 0x0084
	WmNcActivate        = 0x0086
	WmCaptureChanged    = 0x0215

	MaActivateAndEat = 2
	MaNoActivate     = 3
	HtTransparent    = ^uintptr(0)

	SwHide           = 0
	SwShowNoActivate = 4

	SwpNoMove     = 0x0002
	SwpShowWindow = 0x0040

	HwndBottom  = 1
	HwndTopmost = ^uintptr(0)

	GwHwndPrev = 3

	SmCxDrag = 68
	SmCyDrag = 69

	SpiSetWorkArea = 0x002F

	EventSystemForeground   = 0x0003
	EventSystemCaptureStart = 0x0008
	EventSystemCaptureEnd   = 0x0009
	EventObjectCreate       = 0x8000
	EventObjectDestroy      = 0x8001
	EventObjectShow         = 0x8002
	EventObjectHide         = 0x8003
	EventObjectReorder      = 0x8004
	WinEventOutOfContext    = 0x0000
	WinEventSkipOwnProcess  = 0x0002
	ObjIdWindow             = 0
	ObjIdClient             = -4

	MonitorInfoFPrimary     = 1
	MonitorDefaultToPrimary = 1

	ulwAlpha   = 0x2
	acSrcAlpha = 0x1

	spiGetIconTitleLogFont = 0x001F

	smtoAbortIfHung = 0x0002

	pmRemove = 0x0001

	asfwAny = ^uintptr(0)

	seeMaskNoAsync  = 0x00000100
	seeMaskFlagNoUI = 0x00000400
	swShowNormal    = 1

	slrNoUI     = 0x0001
	slrNoUpdate = 0x0008

	shcneCreate      = 0x0002
	shcneDelete      = 0x0004
	shcnfPath        = 0x0005
	shcnfFlushNoWait = 0x3000

	fofSilent               = 0x00000004
	fofRenameOnCollision    = 0x00000008
	fofNoConfirmation       = 0x00000010
	fofNoErrorUI            = 0x00000400
	fofxShowElevationPrompt = 0x00040000
	fofxRecycleOnDelete     = 0x00080000

	sFalse = 1
)

// Rect is the win32 RECT.
type Rect struct{ Left, Top, Right, Bottom int32 }

// Margins is the dwm MARGINS; -1 on all sides turns the whole window into frame.
type Margins struct{ Left, Right, Top, Bottom int32 }

// MonitorInfo is the win32 MONITORINFO; Work is the monitor without the taskbar.
type MonitorInfo struct {
	Size    uint32
	Monitor Rect
	Work    Rect
	Flags   uint32
}

// MonitorInfoEx is the win32 MONITORINFOEXW; Device is the monitor's name such as \\.\DISPLAY1.
type MonitorInfoEx struct {
	MonitorInfo
	Device [32]uint16
}

// WindowPos is the win32 WINDOWPOS that WM_WINDOWPOSCHANGING points to.
type WindowPos struct {
	HWnd, InsertAfter uintptr
	X, Y, CX, CY      int32
	Flags             uint32
}

// PaintStruct is the win32 PAINTSTRUCT.
type PaintStruct struct {
	HDC       uintptr
	Erase     int32
	Paint     Rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

// TrackMouseEventData is the win32 TRACKMOUSEEVENT.
type TrackMouseEventData struct {
	Size      uint32
	Flags     uint32
	HWnd      uintptr
	HoverTime uint32
}

// bitmap is the gdi BITMAP.
type bitmap struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

// bitmapInfo is the gdi BITMAPINFO with its BITMAPINFOHEADER inlined and one unused color entry.
type bitmapInfo struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ClrUsed, ClrImportant        uint32
	Colors                       [1]uint32
}

// blendFunction is the win32 BLENDFUNCTION.
type blendFunction struct {
	Op, Flags, Alpha, Format byte
}

// logFont is the win32 LOGFONTW; a negative height is the size of the font without its line gap.
type logFont struct {
	Height, Width, Escapement, Orientation, Weight int32
	Italic, Underline, StrikeOut, CharSet          byte
	OutPrecision, ClipPrecision, Quality, Pitch    byte
	FaceName                                       [32]uint16
}
