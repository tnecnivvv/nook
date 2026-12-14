package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	mpr = windows.NewLazySystemDLL("mpr.dll")

	procWNetGetConnection = mpr.NewProc("WNetGetConnectionW")
)

// IsNetworkDrive reports whether a drive like "Z:" is mapped to a network share, also while the share is not connected and the drive does not exist.
func IsNetworkDrive(drive string) bool {
	name, err := windows.UTF16PtrFromString(drive)
	if err != nil {
		return false
	}
	var length uint32
	r, _, _ := procWNetGetConnection.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&length)))
	// a mapped drive gives "more data" or "connection unavailable" instead.
	return windows.Errno(r) != windows.ERROR_NOT_CONNECTED
}
