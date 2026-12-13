package win

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")

	procDwmExtendFrameIntoClientArea = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procDwmFlush                     = dwmapi.NewProc("DwmFlush")
	procDwmSetWindowAttribute        = dwmapi.NewProc("DwmSetWindowAttribute")
)

// DwmSetWindowAttribute sets a dwm attribute whose value is a 4 byte BOOL or enum.
func DwmSetWindowAttribute(hwnd uintptr, attr, value uint32) error {
	if r, _, _ := procDwmSetWindowAttribute.Call(hwnd, uintptr(attr), uintptr(unsafe.Pointer(&value)), 4); r != 0 {
		return fmt.Errorf("DwmSetWindowAttribute %d failed with hresult 0x%08X", attr, uint32(r))
	}
	return nil
}

// DwmExtendFrameIntoClientArea lets the dwm frame, and with it the backdrop, reach into the client area.
func DwmExtendFrameIntoClientArea(hwnd uintptr, m *Margins) error {
	if r, _, _ := procDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(unsafe.Pointer(m))); r != 0 {
		return fmt.Errorf("DwmExtendFrameIntoClientArea failed with hresult 0x%08X", uint32(r))
	}
	return nil
}

// DwmFlush waits until dwm has shown the next frame of the display.
func DwmFlush() error {
	if r, _, _ := procDwmFlush.Call(); r != 0 {
		return fmt.Errorf("DwmFlush failed with hresult 0x%08X", uint32(r))
	}
	return nil
}
