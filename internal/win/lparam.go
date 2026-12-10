package win

import "unsafe"

// Note: both helpers read the pointer through the address of lParam, because go vet flags a direct uintptr to unsafe.Pointer conversion; the memory belongs to windows, not to go.

// WindowPosAt returns the WINDOWPOS that the lParam of WM_WINDOWPOSCHANGING points to, for changing it in place.
func WindowPosAt(lParam uintptr) *WindowPos {
	return *(**WindowPos)(unsafe.Pointer(&lParam))
}

// RectAt returns a copy of the RECT that the lParam of WM_DPICHANGED points to.
func RectAt(lParam uintptr) Rect {
	return **(**Rect)(unsafe.Pointer(&lParam))
}
