package win

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	procShellExecuteExW             = shell32.NewProc("ShellExecuteExW")
	procShellNotifyIconW            = shell32.NewProc("Shell_NotifyIconW")
)

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	hwnd       uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instApp    uintptr
	idList     uintptr
	class      *uint16
	keyClass   uintptr
	hotKey     uint32
	icon       uintptr
	process    uintptr
}

// ShellExecute opens a file with its default action, like a double click in explorer, and waits until the start is handed over; it shows no error dialog, and a cancelled admin prompt returns ERROR_CANCELLED.
func ShellExecute(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	info := shellExecuteInfo{mask: seeMaskNoAsync | seeMaskFlagNoUI, file: p, show: swShowNormal}
	info.size = uint32(unsafe.Sizeof(info))
	if r, _, err := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		return err
	}
	return nil
}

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
