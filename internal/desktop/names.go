package desktop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// shellItemGetDisplayName is the vtable slot of IShellItem for the path.
const shellItemGetDisplayName = 5

// sigdnFileSysPath asks a shell item for its path on disk.
const sigdnFileSysPath = 0x80058000

var iidShellItem = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}

// names returns the path of every icon in the order of the view.
// Icons without a file, like the recycle bin, have an empty one.
func names(fv *com.Object) ([]string, error) {
	n, err := itemCount(fv)
	if err != nil {
		return nil, err
	}
	files := make([]string, n)
	for i := range n {
		files[i] = path(fv, i)
	}
	return files, nil
}

func path(fv *com.Object, i int32) string {
	var item *com.Object
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewGetItem], uintptr(unsafe.Pointer(fv)), uintptr(i), uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	if int32(hr) < 0 || item == nil {
		return ""
	}
	defer item.Release()
	var s *uint16
	if hr, _, _ := syscall.SyscallN(item.Vtbl[shellItemGetDisplayName], uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&s))); int32(hr) < 0 {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(s))
	return windows.UTF16PtrToString(s)
}
