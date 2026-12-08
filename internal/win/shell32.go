package win

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	procShellNotifyIconW            = shell32.NewProc("Shell_NotifyIconW")
)

// ShellNotifyIcon adds, changes or removes a tray icon.
func ShellNotifyIcon(message uint32, data *NotifyIconData) error {
	data.Size = uint32(unsafe.Sizeof(*data))
	if r, _, err := procShellNotifyIconW.Call(uintptr(message), uintptr(unsafe.Pointer(data))); r == 0 {
		return err
	}
	return nil
}

// ShellItem returns the interface iid of the shell item for an absolute path.
func ShellItem(path string, iid *windows.GUID) (*com.Object, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var o *com.Object
	hr, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&o)))
	if err := com.Check("SHCreateItemFromParsingName", hr); err != nil {
		return nil, err
	}
	return o, nil
}
