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
// Windows counts the real buttons, so swapped ones are swapped back.
func LeftButtonDown() bool {
	vk := vkLButton
	if GetSystemMetricsForDpi(smSwapButton, 96) != 0 {
		vk = vkRButton
	}
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

// WindowFromPoint returns the window a click at p would reach.
func WindowFromPoint(p Point) uintptr {
	r, _, _ := procWindowFromPoint.Call(uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32)
	return r
}
