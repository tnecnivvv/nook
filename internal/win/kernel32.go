package win

import "golang.org/x/sys/windows"

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procVirtualAllocEx = kernel32.NewProc("VirtualAllocEx")
	procVirtualFreeEx  = kernel32.NewProc("VirtualFreeEx")
)

// VirtualAllocEx reserves size bytes of read and write memory inside another process and returns their address there.
func VirtualAllocEx(process windows.Handle, size uintptr) (uintptr, error) {
	r, _, err := procVirtualAllocEx.Call(uintptr(process), 0, size, windows.MEM_COMMIT|windows.MEM_RESERVE, windows.PAGE_READWRITE)
	if r == 0 {
		return 0, err
	}
	return r, nil
}

// VirtualFreeEx releases memory that VirtualAllocEx reserved inside another process.
func VirtualFreeEx(process windows.Handle, addr uintptr) error {
	if r, _, err := procVirtualFreeEx.Call(uintptr(process), addr, 0, windows.MEM_RELEASE); r == 0 {
		return err
	}
	return nil
}
