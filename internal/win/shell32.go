package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
)

// ShellNotifyIcon adds, changes or removes a tray icon.
func ShellNotifyIcon(message uint32, data *NotifyIconData) error {
	data.Size = uint32(unsafe.Sizeof(*data))
	if r, _, err := procShellNotifyIconW.Call(uintptr(message), uintptr(unsafe.Pointer(data))); r == 0 {
		return err
	}
	return nil
}
