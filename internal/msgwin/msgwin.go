// Package msgwin owns nook's hidden top-level window and the message loop that drives the program.
package msgwin

import (
	"log"
	"time"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// Handler gets every message of the hidden window and reports whether it handled it.
type Handler func(msg uint32, wParam, lParam uintptr) bool

// Window is the hidden window; there is one per process because the window procedure is one global callback.
type Window struct {
	HWnd     uintptr
	Instance uintptr
}

// fallbackFrame is the wait between frames when dwm cannot be asked for the next one.
const fallbackFrame = 16 * time.Millisecond

var handler Handler

// New creates the hidden window; it is a normal top-level window, never shown, so it still gets broadcasts like TaskbarCreated.
func New(class string, h Handler) (*Window, error) {
	var module windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &module); err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(class)
	if err != nil {
		return nil, err
	}
	handler = h
	wc := win.WndClassEx{WndProc: windows.NewCallback(wndProc), Instance: uintptr(module), ClassName: name}
	if _, err := win.RegisterClassEx(&wc); err != nil {
		return nil, err
	}
	hwnd, err := win.CreateWindowEx(win.WsExToolWindow, class, "Nook", win.WsPopup, 0, 0, 0, 0, 0, uintptr(module))
	if err != nil {
		return nil, err
	}
	host = hwnd
	return &Window{HWnd: hwnd, Instance: uintptr(module)}, nil
}

// Close destroys the window, which ends the message loop.
func (w *Window) Close() error {
	return win.DestroyWindow(w.HWnd)
}

// Run pumps messages until the window is destroyed and returns the exit code.
// While animations run it steps them once per display frame.
func Run() (int, error) {
	var m win.Msg
	for {
		if len(running) > 0 {
			running.step()
			for win.PeekMessage(&m) {
				if m.Message == win.WmQuit {
					return int(m.WParam), nil
				}
				win.TranslateMessage(&m)
				win.DispatchMessage(&m)
			}
			if err := win.DwmFlush(); err != nil {
				// without the wait for dwm the frames would run as fast as the cpu allows.
				log.Printf("animation: %v", err)
				time.Sleep(fallbackFrame)
			}
			continue
		}
		r, err := win.GetMessage(&m)
		if r == 0 {
			return int(m.WParam), nil
		}
		if r == -1 {
			return 1, err
		}
		win.TranslateMessage(&m)
		win.DispatchMessage(&m)
	}
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if msg == wmFrame {
		frame()
		return 0
	}
	if handler != nil && handler(uint32(msg), wParam, lParam) {
		return 0
	}
	if msg == win.WmDestroy {
		win.PostQuitMessage(0)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}
