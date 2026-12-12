package win

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

var (
	clsidShellLink = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidPersistFile = windows.GUID{Data1: 0x0000010b, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidShellLink   = windows.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

// vtable slots of IPersistFile and IShellLinkW.
const (
	persistFileLoad  = 5
	shellLinkResolve = 19
)

// searchMs is how long windows may look for a moved target.
const searchMs = 1000

// targetMissing reports whether the target of a .lnk file does not exist and is not found elsewhere either; it shows nothing, needs com on the calling thread and returns false for a file it cannot read.
func targetMissing(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	link, err := com.Create(&clsidShellLink, &iidShellLink)
	if err != nil {
		return false
	}
	defer link.Release()
	file, err := link.Query(&iidPersistFile)
	if err != nil {
		return false
	}
	defer file.Release()
	if hr, _, _ := syscall.SyscallN(file.Vtbl[persistFileLoad], uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(p)), 0); hr != 0 {
		return false
	}
	hr, _, _ := syscall.SyscallN(link.Vtbl[shellLinkResolve], uintptr(unsafe.Pointer(link)), 0, slrNoUI|slrNoUpdate|searchMs<<16)
	return hr == sFalse
}
