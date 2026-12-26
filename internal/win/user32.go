package win

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")

	procAllowSetForegroundWindow   = user32.NewProc("AllowSetForegroundWindow")
	procBeginPaint                 = user32.NewProc("BeginPaint")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procDestroyIcon                = user32.NewProc("DestroyIcon")
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procEndPaint                   = user32.NewProc("EndPaint")
	procEnumDisplayMonitors        = user32.NewProc("EnumDisplayMonitors")
	procFindWindowExW              = user32.NewProc("FindWindowExW")
	procFindWindowW                = user32.NewProc("FindWindowW")
	procGetCaretBlinkTime          = user32.NewProc("GetCaretBlinkTime")
	procGetCursorPos               = user32.NewProc("GetCursorPos")
	procGetDoubleClickTime         = user32.NewProc("GetDoubleClickTime")
	procGetDpiForWindow            = user32.NewProc("GetDpiForWindow")
	procGetKeyState                = user32.NewProc("GetKeyState")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procGetMonitorInfoW            = user32.NewProc("GetMonitorInfoW")
	procGetSystemMetricsForDpi     = user32.NewProc("GetSystemMetricsForDpi")
	procGetWindow                  = user32.NewProc("GetWindow")
	procGetWindowRect              = user32.NewProc("GetWindowRect")
	procInvalidateRect             = user32.NewProc("InvalidateRect")
	procKillTimer                  = user32.NewProc("KillTimer")
	procLoadCursorW                = user32.NewProc("LoadCursorW")
	procMapWindowPoints            = user32.NewProc("MapWindowPoints")
	procMonitorFromPoint           = user32.NewProc("MonitorFromPoint")
	procPeekMessageW               = user32.NewProc("PeekMessageW")
	procPostMessageW               = user32.NewProc("PostMessageW")
	procPostQuitMessage            = user32.NewProc("PostQuitMessage")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procRegisterWindowMessageW     = user32.NewProc("RegisterWindowMessageW")
	procReleaseCapture             = user32.NewProc("ReleaseCapture")
	procSendMessageW               = user32.NewProc("SendMessageW")
	procSendMessageTimeoutW        = user32.NewProc("SendMessageTimeoutW")
	procSetCapture                 = user32.NewProc("SetCapture")
	procSetForegroundWindow        = user32.NewProc("SetForegroundWindow")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procGetWindowLongPtr           = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtr           = user32.NewProc("SetWindowLongPtrW")
	procSetTimer                   = user32.NewProc("SetTimer")
	procSetWinEventHook            = user32.NewProc("SetWinEventHook")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procSystemParametersInfoForDpi = user32.NewProc("SystemParametersInfoForDpi")
	procSystemParametersInfoW      = user32.NewProc("SystemParametersInfoW")
	procTrackMouseEvent            = user32.NewProc("TrackMouseEvent")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
	procUnhookWinEvent             = user32.NewProc("UnhookWinEvent")
	procUpdateLayeredWindow        = user32.NewProc("UpdateLayeredWindow")
	procUpdateWindow               = user32.NewProc("UpdateWindow")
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

// PeekMessage takes the next waiting message out of the queue without waiting and reports whether there was one.
func PeekMessage(m *Msg) bool {
	r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(m)), 0, 0, 0, pmRemove)
	return r != 0
}

// UpdateWindow paints a window right away if it has anything to paint, instead of waiting for the message loop.
func UpdateWindow(hwnd uintptr) {
	_, _, _ = procUpdateWindow.Call(hwnd)
}

// PostQuitMessage makes GetMessage return 0 with the given exit code.
func PostQuitMessage(code int32) {
	_, _, _ = procPostQuitMessage.Call(uintptr(code))
}

// AllowSetForegroundWindow lets any process bring a window to the front once; only the process that has the input may pass that right on.
func AllowSetForegroundWindow() error {
	if r, _, err := procAllowSetForegroundWindow.Call(asfwAny); r == 0 {
		return err
	}
	return nil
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

// SetClickThrough lets the mouse and drags through a layered window, or not.
func SetClickThrough(hwnd uintptr, on bool) error {
	old, _, err := procGetWindowLongPtr.Call(hwnd, gwlExStyle)
	if old == 0 {
		return err
	}
	style := old &^ WsExTransparent
	if on {
		style = old | WsExTransparent
	}
	if r, _, err := procSetWindowLongPtr.Call(hwnd, gwlExStyle, style); r == 0 {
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

// GetDoubleClickTime returns the double click time in milliseconds, which windows also waits before it shows a tooltip.
func GetDoubleClickTime() uint32 {
	r, _, _ := procGetDoubleClickTime.Call()
	return uint32(r)
}

// GetCaretBlinkTime returns the time in milliseconds a text caret stays on or off while it blinks, or the highest uint32 when blinking is turned off.
func GetCaretBlinkTime() uint32 {
	r, _, _ := procGetCaretBlinkTime.Call()
	return uint32(r)
}

// KeyDown reports whether a key was held down when the message being handled was sent.
func KeyDown(vk int) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return int16(r) < 0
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

// GetDpiForWindow returns the dpi of a window, also of another process, or 0 when hwnd is no window.
func GetDpiForWindow(hwnd uintptr) uint32 {
	r, _, _ := procGetDpiForWindow.Call(hwnd)
	return uint32(r)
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

// FindWindow returns the top-level window of a class, or 0 if there is none.
func FindWindow(class string) uintptr {
	c, err := windows.UTF16PtrFromString(class)
	if err != nil {
		return 0
	}
	r, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(c)), 0)
	return r
}

// PostMessage puts a message in a window's queue and returns without waiting.
func PostMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) error {
	if r, _, err := procPostMessageW.Call(hwnd, uintptr(msg), wParam, lParam); r == 0 {
		return err
	}
	return nil
}

// GetMonitorInfoEx fills the size, work area and device name of a monitor.
func GetMonitorInfoEx(monitor uintptr, mi *MonitorInfoEx) error {
	mi.Size = uint32(unsafe.Sizeof(*mi))
	if r, _, err := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(mi))); r == 0 {
		return err
	}
	return nil
}

// EnumDisplayMonitors calls cb once per monitor; cb is a windows.NewCallback of func(monitor, dc, rect, data uintptr) uintptr that returns 1 to go on.
func EnumDisplayMonitors(cb uintptr) error {
	if r, _, err := procEnumDisplayMonitors.Call(0, 0, cb, 0); r == 0 {
		return err
	}
	return nil
}

// FindWindowEx returns the next child of parent after the child after with the class, or 0; parent 0 searches the top-level windows.
func FindWindowEx(parent, after uintptr, class string) uintptr {
	c, err := windows.UTF16PtrFromString(class)
	if err != nil {
		return 0
	}
	r, _, _ := procFindWindowExW.Call(parent, after, uintptr(unsafe.Pointer(c)), 0)
	return r
}

// GetWindow returns the window in relation cmd to hwnd, such as the one above it in the z-order, or 0.
func GetWindow(hwnd uintptr, cmd uint32) uintptr {
	r, _, _ := procGetWindow.Call(hwnd, uintptr(cmd))
	return r
}

// GetWindowRect returns the rectangle of a window in screen pixels.
func GetWindowRect(hwnd uintptr) (Rect, error) {
	var r Rect
	if ok, _, err := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return Rect{}, err
	}
	return r, nil
}

// GetCursorPos returns the mouse position in screen pixels.
func GetCursorPos() (Point, error) {
	var p Point
	if r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); r == 0 {
		return Point{}, err
	}
	return p, nil
}

// GetSystemMetricsForDpi returns a system size, such as the drag threshold, scaled for dpi.
func GetSystemMetricsForDpi(index int32, dpi uint32) int32 {
	r, _, _ := procGetSystemMetricsForDpi.Call(uintptr(index), uintptr(dpi))
	return int32(r)
}

// SetCapture sends all mouse messages to hwnd until ReleaseCapture, also outside the window while the button is down.
func SetCapture(hwnd uintptr) {
	_, _, _ = procSetCapture.Call(hwnd)
}

// ReleaseCapture ends SetCapture; the window gets WM_CAPTURECHANGED.
func ReleaseCapture() {
	_, _, _ = procReleaseCapture.Call()
}

// SendMessage hands a message to a window procedure and waits for its result.
func SendMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

// SendMessageTimeout sends a message to a window of another process and gives up after ms milliseconds, or right away while that process hangs.
func SendMessageTimeout(hwnd uintptr, msg uint32, wParam, lParam uintptr, ms uint32) (uintptr, error) {
	var result uintptr
	if r, _, err := procSendMessageTimeoutW.Call(hwnd, uintptr(msg), wParam, lParam, smtoAbortIfHung, uintptr(ms), uintptr(unsafe.Pointer(&result))); r == 0 {
		return 0, err
	}
	return result, nil
}

// MapWindowRect turns r from the client coordinates of window from into those of window to, or into screen coordinates when to is 0.
func MapWindowRect(from, to uintptr, r *Rect) {
	_, _, _ = procMapWindowPoints.Call(from, to, uintptr(unsafe.Pointer(r)), 2)
}

// SetWinEventHook calls cb for the events first to last of process pid, or of all processes for pid 0, from this thread's message loop; cb is a windows.NewCallback with seven uintptr arguments.
func SetWinEventHook(first, last uint32, cb uintptr, pid, flags uint32) (uintptr, error) {
	r, _, _ := procSetWinEventHook.Call(uintptr(first), uintptr(last), 0, cb, uintptr(pid), 0, uintptr(flags))
	if r == 0 {
		return 0, errors.New("SetWinEventHook failed")
	}
	return r, nil
}

// UnhookWinEvent removes a hook set with SetWinEventHook.
func UnhookWinEvent(hook uintptr) {
	_, _, _ = procUnhookWinEvent.Call(hook)
}

// UpdateLayeredWindow shows the premultiplied 32 bit pixels selected into dc as the whole window and puts it at x, y with size w x h.
func UpdateLayeredWindow(hwnd, dc uintptr, x, y, w, h int32) error {
	pos, size, src := Point{X: x, Y: y}, Point{X: w, Y: h}, Point{}
	blend := blendFunction{Alpha: 255, Format: acSrcAlpha}
	if r, _, err := procUpdateLayeredWindow.Call(hwnd, 0, uintptr(unsafe.Pointer(&pos)), uintptr(unsafe.Pointer(&size)), dc,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha); r == 0 {
		return err
	}
	return nil
}

// IconTitleFont returns the font family and size in dip that windows uses for the names of desktop icons, read for a monitor with dpi so the size is exact there.
// Note: a positive font height includes the space above the letters, so a font stored that way comes out a little larger.
func IconTitleFont(dpi uint32) (string, float32, error) {
	var lf logFont
	if r, _, err := procSystemParametersInfoForDpi.Call(spiGetIconTitleLogFont, unsafe.Sizeof(lf), uintptr(unsafe.Pointer(&lf)), 0, uintptr(dpi)); r == 0 {
		return "", 0, err
	}
	h := lf.Height
	if h < 0 {
		h = -h
	}
	return windows.UTF16ToString(lf.FaceName[:]), float32(h) * 96 / float32(dpi), nil
}
