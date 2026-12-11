package desktop

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// list view messages and values for reading the image rectangles of the desktop icons.
const (
	lvmGetItemCount = 0x1004
	lvmGetItemRect  = 0x100E
	lvirIcon        = 1
	sendTimeoutMs   = 1000
	blockSize       = 4096
)

// imageCenters asks explorer's icon list for the image rectangle of every icon and returns the image centers in screen pixels; the list writes its answers into memory inside explorer, so a block is reserved there for this one read.
// Note: virus scanners can report the write into explorer's memory as suspicious and block it, then Read falls back to the reported positions.
// Note: a hanging explorer ends the whole read at the first timeout, not one second per icon.
func imageCenters(list uintptr) ([]win.Point, error) {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(list), &pid); err != nil {
		return nil, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_VM_OPERATION|windows.PROCESS_VM_READ|windows.PROCESS_VM_WRITE, false, pid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(process) }()
	block, err := win.VirtualAllocEx(process, blockSize)
	if err != nil {
		return nil, err
	}
	defer func() { _ = win.VirtualFreeEx(process, block) }()
	n, err := win.SendMessageTimeout(list, lvmGetItemCount, 0, 0, sendTimeoutMs)
	if err != nil {
		return nil, fmt.Errorf("LVM_GETITEMCOUNT: %w", err)
	}
	pts := make([]win.Point, 0, n)
	for i := range n {
		// the list reads which rectangle to give from left.
		r := win.Rect{Left: lvirIcon}
		if err := windows.WriteProcessMemory(process, block, (*byte)(unsafe.Pointer(&r)), unsafe.Sizeof(r), nil); err != nil {
			return nil, err
		}
		ok, err := win.SendMessageTimeout(list, lvmGetItemRect, i, block, sendTimeoutMs)
		if err != nil {
			return nil, fmt.Errorf("LVM_GETITEMRECT: %w", err)
		}
		if ok == 0 {
			return nil, fmt.Errorf("LVM_GETITEMRECT failed for icon %d", i)
		}
		if err := windows.ReadProcessMemory(process, block, (*byte)(unsafe.Pointer(&r)), unsafe.Sizeof(r), nil); err != nil {
			return nil, err
		}
		win.MapWindowRect(list, 0, &r)
		pts = append(pts, center(r))
	}
	return pts, nil
}

// center returns the center of r, rounded towards its top left.
func center(r win.Rect) win.Point {
	return win.Point{X: r.Left + (r.Right-r.Left)/2, Y: r.Top + (r.Bottom-r.Top)/2}
}
