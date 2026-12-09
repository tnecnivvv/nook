package app

import (
	"errors"
	"time"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// CloseRunning asks a running nook to quit through its hidden window and waits up to timeout for its process to end.
func CloseRunning(class string, timeout time.Duration) error {
	hwnd := win.FindWindow(class)
	if hwnd == 0 {
		return nil
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid); err != nil {
		return err
	}
	p, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(p) }()
	if err := win.PostMessage(hwnd, win.WmClose, 0, 0); err != nil {
		return err
	}
	ev, err := windows.WaitForSingleObject(p, uint32(timeout.Milliseconds()))
	if err != nil {
		return err
	}
	if ev != windows.WAIT_OBJECT_0 {
		return errors.New("the running nook did not quit in time")
	}
	return nil
}
