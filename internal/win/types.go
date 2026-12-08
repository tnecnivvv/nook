// Package win holds the win32 bindings nook needs that golang.org/x/sys/windows does not cover.
package win

import "golang.org/x/sys/windows"

// window styles, messages and flags, named like the windows sdk without underscores.
const (
	WsPopup        = 0x80000000
	WsExToolWindow = 0x00000080

	WmNull          = 0x0000
	WmDestroy       = 0x0002
	WmSettingChange = 0x001A
	WmContextMenu   = 0x007B
	WmDisplayChange = 0x007E
	WmDpiChanged    = 0x02E0
	WmUser          = 0x0400
	WmApp           = 0x8000

	MfString       = 0x0000
	TpmRightButton = 0x0002
	TpmBottomAlign = 0x0020
	TpmNoNotify    = 0x0080
	TpmReturnCmd   = 0x0100

	NimAdd        = 0x0
	NimModify     = 0x1
	NimDelete     = 0x2
	NimSetVersion = 0x4

	NifMessage = 0x01
	NifIcon    = 0x02
	NifTip     = 0x04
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
