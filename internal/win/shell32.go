package win

import (
	"errors"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procSHChangeNotify              = shell32.NewProc("SHChangeNotify")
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

// ErrTargetMissing says that a shortcut points to something that does not exist.
var ErrTargetMissing = errors.New("the target of the shortcut is missing")

// ShellExecute opens a file with its default action, like a double click in explorer, and waits until the start is handed over; it shows no error dialog, a cancelled admin prompt returns ERROR_CANCELLED and a .lnk without its target ErrTargetMissing.
func ShellExecute(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// ShellExecuteEx searches for twice as long and then returns ERROR_CANCELLED, the same as for a cancelled admin prompt.
	if strings.EqualFold(filepath.Ext(path), ".lnk") && targetMissing(path) {
		return ErrTargetMissing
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

// NotifyCreated tells explorer about a new file, which it otherwise shows about a second later; it does not wait for explorer.
func NotifyCreated(path string) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	_, _, _ = procSHChangeNotify.Call(shcneCreate, shcnfPath|shcnfFlushNoWait, uintptr(unsafe.Pointer(p)), 0)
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
