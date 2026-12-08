package win

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")

	procAppendMenuW                = user32.NewProc("AppendMenuW")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procCreatePopupMenu            = user32.NewProc("CreatePopupMenu")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procDestroyIcon                = user32.NewProc("DestroyIcon")
	procDestroyMenu                = user32.NewProc("DestroyMenu")
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procEndPaint                   = user32.NewProc("EndPaint")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procGetMonitorInfoW            = user32.NewProc("GetMonitorInfoW")
	procInvalidateRect             = user32.NewProc("InvalidateRect")
	procKillTimer                  = user32.NewProc("KillTimer")
	procLoadCursorW                = user32.NewProc("LoadCursorW")
	procMonitorFromPoint           = user32.NewProc("MonitorFromPoint")
	procPostMessageW               = user32.NewProc("PostMessageW")
	procPostQuitMessage            = user32.NewProc("PostQuitMessage")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW     = user32.NewProc("RegisterWindowMessageW")
	procSetForegroundWindow        = user32.NewProc("SetForegroundWindow")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procSetTimer                   = user32.NewProc("SetTimer")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procSystemParametersInfoW      = user32.NewProc("SystemParametersInfoW")
	procTrackMouseEvent            = user32.NewProc("TrackMouseEvent")
	procTrackPopupMenuEx           = user32.NewProc("TrackPopupMenuEx")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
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

// ShowWindow shows or hides a window.
func ShowWindow(hwnd uintptr, cmd int32) {
	_, _, _ = procShowWindow.Call(hwnd, uintptr(cmd))
}

// SetWindowPos moves, sizes or reorders a window.
func SetWindowPos(hwnd, after uintptr, x, y, w, h int32, flags uint32) error {
	if r, _, err := procSetWindowPos.Call(hwnd, after, uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(flags)); r == 0 {
		return err
	}
	return nil
}

// SetLayeredWindowAttributes sets the opacity of a layered window, 0 is invisible and 255 opaque.
func SetLayeredWindowAttributes(hwnd uintptr, alpha byte) error {
	if r, _, err := procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(alpha), LwaAlpha); r == 0 {
		return err
	}
	return nil
}

// SetTimer sends the window WM_TIMER with the given id every ms milliseconds.
func SetTimer(hwnd, id uintptr, ms uint32) error {
	if r, _, err := procSetTimer.Call(hwnd, id, uintptr(ms), 0); r == 0 {
		return err
	}
	return nil
}

// KillTimer stops a timer started with SetTimer.
func KillTimer(hwnd, id uintptr) {
	_, _, _ = procKillTimer.Call(hwnd, id)
}

// BeginPaint starts painting in WM_PAINT and validates the window.
func BeginPaint(hwnd uintptr, ps *PaintStruct) {
	_, _, _ = procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(ps)))
}

// EndPaint ends painting started with BeginPaint.
func EndPaint(hwnd uintptr, ps *PaintStruct) {
	_, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(ps)))
}

// InvalidateRect marks the whole window for repainting.
func InvalidateRect(hwnd uintptr) {
	_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
}

// TrackMouseEvent asks windows for WM_MOUSELEAVE when the mouse leaves the window.
func TrackMouseEvent(t *TrackMouseEventData) error {
	t.Size = uint32(unsafe.Sizeof(*t))
	if r, _, err := procTrackMouseEvent.Call(uintptr(unsafe.Pointer(t))); r == 0 {
		return err
	}
	return nil
}

// MonitorFromPoint returns the monitor that contains a screen point.
func MonitorFromPoint(p Point, flags uint32) uintptr {
	// Note: the point goes by value in one register, which is how amd64 passes an 8 byte struct.
	r, _, _ := procMonitorFromPoint.Call(uintptr(uint32(p.X))|uintptr(uint32(p.Y))<<32, uintptr(flags))
	return r
}

// GetMonitorInfo fills the size and work area of a monitor.
func GetMonitorInfo(monitor uintptr, mi *MonitorInfo) error {
	mi.Size = uint32(unsafe.Sizeof(*mi))
	if r, _, err := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(mi))); r == 0 {
		return err
	}
	return nil
}

// AnimationsEnabled reports whether "animation effects" is on in the windows settings.
func AnimationsEnabled() bool {
	var on int32
	if r, _, _ := procSystemParametersInfoW.Call(SpiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&on)), 0); r == 0 {
		return true
	}
	return on != 0
}

// LoadCursor returns one of the shared system cursors.
func LoadCursor(id uintptr) uintptr {
	r, _, _ := procLoadCursorW.Call(0, id)
	return r
}
