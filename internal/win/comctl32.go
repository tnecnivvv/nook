package win

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")

	procLoadIconMetric = comctl32.NewProc("LoadIconMetric")
)

// LoadIconMetric loads an icon resource at the size windows uses for the current dpi; it needs common controls v6.
func LoadIconMetric(instance uintptr, name string, metric int32) (uintptr, error) {
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	var icon uintptr
	if r, _, _ := procLoadIconMetric.Call(instance, uintptr(unsafe.Pointer(n)), uintptr(metric), uintptr(unsafe.Pointer(&icon))); r != 0 {
		return 0, fmt.Errorf("LoadIconMetric failed with hresult 0x%08X", uint32(r))
	}
	return icon, nil
}
