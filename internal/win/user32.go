package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")

	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procTrackPopupMenuEx       = user32.NewProc("TrackPopupMenuEx")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
)

// RegisterClassEx registers a window class and returns its atom.
func RegisterClassEx(wc *WndClassEx) (uint16, error) {
	wc.Size = uint32(unsafe.Sizeof(*wc))
	r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(wc)))
	if r == 0 {
		return 0, err
	}
	return uint16(r), nil
}

// CreateWindowEx creates a window of a registered class and returns its handle.
func CreateWindowEx(exStyle uint32, class, title string, style uint32, x, y, w, h int32, parent, instance uintptr) (uintptr, error) {
	c, err := windows.UTF16PtrFromString(class)
	if err != nil {
		return 0, err
	}
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	r, _, err := procCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, 0, instance, 0)
	if r == 0 {
		return 0, err
	}
	return r, nil
}

// DefWindowProc runs the default handling for a message.
func DefWindowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

// DestroyWindow destroys a window, windows then sends it WM_DESTROY.
func DestroyWindow(hwnd uintptr) error {
	if r, _, err := procDestroyWindow.Call(hwnd); r == 0 {
		return err
	}
	return nil
}

// GetMessage waits for the next message and returns 0 on WM_QUIT and -1 on error.
func GetMessage(m *Msg) (int32, error) {
	r, _, err := procGetMessageW.Call(uintptr(unsafe.Pointer(m)), 0, 0, 0)
	if int32(r) == -1 {
		return -1, err
	}
	return int32(r), nil
}

// TranslateMessage turns key presses into character messages.
func TranslateMessage(m *Msg) {
	_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(m)))
}

// DispatchMessage hands a message to its window procedure.
func DispatchMessage(m *Msg) {
	_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(m)))
}

// PostMessage queues a message for a window without waiting.
func PostMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) {
	_, _, _ = procPostMessageW.Call(hwnd, uintptr(msg), wParam, lParam)
}

// PostQuitMessage makes GetMessage return 0 with the given exit code.
func PostQuitMessage(code int32) {
	_, _, _ = procPostQuitMessage.Call(uintptr(code))
}

// RegisterWindowMessage returns the session-wide id for a named message.
func RegisterWindowMessage(name string) (uint32, error) {
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	r, _, err := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(n)))
	if r == 0 {
		return 0, err
	}
	return uint32(r), nil
}

// SetForegroundWindow brings a window of this process to the front.
func SetForegroundWindow(hwnd uintptr) {
	_, _, _ = procSetForegroundWindow.Call(hwnd)
}

// CreatePopupMenu creates an empty popup menu.
func CreatePopupMenu() (uintptr, error) {
	r, _, err := procCreatePopupMenu.Call()
	if r == 0 {
		return 0, err
	}
	return r, nil
}

// AppendMenu adds a text item with a command id to a menu.
func AppendMenu(menu uintptr, flags uint32, id uintptr, text string) error {
	t, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	if r, _, err := procAppendMenuW.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(t))); r == 0 {
		return err
	}
	return nil
}

// TrackPopupMenuEx shows a menu at a screen point and, with TpmReturnCmd, returns the chosen id or 0.
func TrackPopupMenuEx(menu uintptr, flags uint32, x, y int32, hwnd uintptr) uintptr {
	r, _, _ := procTrackPopupMenuEx.Call(menu, uintptr(flags), uintptr(x), uintptr(y), hwnd, 0)
	return r
}

// DestroyMenu frees a menu.
func DestroyMenu(menu uintptr) {
	_, _, _ = procDestroyMenu.Call(menu)
}

// DestroyIcon frees an icon created by LoadIconMetric.
func DestroyIcon(icon uintptr) {
	_, _, _ = procDestroyIcon.Call(icon)
}
