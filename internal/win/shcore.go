package win

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shcore = windows.NewLazySystemDLL("shcore.dll")

	procGetDpiForMonitor = shcore.NewProc("GetDpiForMonitor")
)

// DpiForMonitor returns the effective dpi of a monitor, 96 at 100 % scaling.
func DpiForMonitor(monitor uintptr) (uint32, error) {
	var x, y uint32
	if r, _, _ := procGetDpiForMonitor.Call(monitor, MdtEffectiveDpi, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); r != 0 {
		return 0, fmt.Errorf("GetDpiForMonitor failed with hresult 0x%08X", uint32(r))
	}
	return x, nil
}
