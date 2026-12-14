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
	shellLinkGetPath = 3
	shellLinkResolve = 19
)

// searchMs is how long windows may look for a moved target.
const searchMs = 1000

// LinkTarget returns the path a .lnk file points to, without looking whether something is there; it is empty for a target that is not a file, like a store app, and needs com on the calling thread.
func LinkTarget(path string) (string, error) {
	link, err := openLink(path)
	if err != nil {
		return "", err
	}
	defer link.Release()
	var buf [windows.MAX_PATH]uint16
	hr, _, _ := syscall.SyscallN(link.Vtbl[shellLinkGetPath], uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
	if err := com.Check("IShellLink::GetPath", hr); err != nil {
		return "", err
	}
	if hr == sFalse {
		return "", nil
	}
	return windows.UTF16ToString(buf[:]), nil
}

// TargetMissing reports whether the target of a .lnk file does not exist and is not found elsewhere either; it shows nothing, needs com on the calling thread and returns false for a file it cannot read.
func TargetMissing(path string) bool {
	link, err := openLink(path)
	if err != nil {
		return false
	}
	defer link.Release()
	hr, _, _ := syscall.SyscallN(link.Vtbl[shellLinkResolve], uintptr(unsafe.Pointer(link)), 0, slrNoUI|slrNoUpdate|searchMs<<16)
	return hr == sFalse
}

// openLink reads a .lnk file into a new IShellLinkW.
func openLink(path string) (*com.Object, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	link, err := com.Create(&clsidShellLink, &iidShellLink)
	if err != nil {
		return nil, err
	}
	file, err := link.Query(&iidPersistFile)
	if err != nil {
		link.Release()
		return nil, err
	}
	defer file.Release()
	hr, _, _ := syscall.SyscallN(file.Vtbl[persistFileLoad], uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(p)), 0)
	if err := com.Check("IPersistFile::Load", hr); err != nil {
		link.Release()
		return nil, err
	}
	return link, nil
}
