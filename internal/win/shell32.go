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

// ShellExecute opens a file like a double click, without an error dialog.
// A cancelled admin prompt returns ERROR_CANCELLED, a dead .lnk ErrTargetMissing.
func ShellExecute(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// ShellExecuteEx would return ERROR_CANCELLED for it too, after a long search.
	if strings.EqualFold(filepath.Ext(path), ".lnk") && TargetMissing(path) {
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

// NotifyCreated tells explorer about a new file and does not wait for it.
// Without it the file shows up about a second later.
func NotifyCreated(path string) { notifyFile(shcneCreate, path) }

// NotifyDeleted is NotifyCreated for a file that is gone.
func NotifyDeleted(path string) { notifyFile(shcneDelete, path) }

func notifyFile(event uintptr, path string) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	_, _, _ = procSHChangeNotify.Call(event, shcnfPath|shcnfFlushNoWait, uintptr(unsafe.Pointer(p)), 0)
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
