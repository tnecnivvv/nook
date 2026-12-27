package win

var (
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	procWindowFromPoint  = user32.NewProc("WindowFromPoint")
)

const (
	vkLButton    = 1
	vkRButton    = 2
	smSwapButton = 23
)

// LeftButtonDown reports whether the main mouse button is held down now.
func LeftButtonDown() bool { return buttonDown(vkLButton, vkRButton) }

// RightButtonDown reports whether the other mouse button is held down now.
func RightButtonDown() bool { return buttonDown(vkRButton, vkLButton) }

// buttonDown reports whether button vk is held down.
// Windows counts the real buttons, so with swapped ones it asks for the other.
func buttonDown(vk, swapped uintptr) bool {
	if GetSystemMetricsForDpi(smSwapButton, 96) != 0 {
		vk = swapped
	}
	r, _, _ := procGetAsyncKeyState.Call(vk)
	return int16(r) < 0
}

// EscapeDown reports whether esc is held down now, whoever has the focus.
func EscapeDown() bool {
	r, _, _ := procGetAsyncKeyState.Call(VkEscape)
	return int16(r) < 0
}

// WindowFromPoint returns the window a click at p would reach.
func WindowFromPoint(p Point) uintptr {
	r, _, _ := procWindowFromPoint.Call(uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32)
	return r
}
