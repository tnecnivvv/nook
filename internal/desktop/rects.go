package desktop

import (
	"errors"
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

// iconList reads image rectangles from explorer's icon list; the list writes its answers into a block of memory inside explorer.
// Note: virus scanners can report the write into explorer's memory as suspicious and block it, then Read falls back to the reported positions.
type iconList struct {
	hwnd    uintptr
	process windows.Handle
	block   uintptr
	late    bool // an answer is still on its way, so the block belongs to explorer now
}

var errLate = errors.New("the icon list did not answer in time")

func openList(hwnd uintptr) (*iconList, error) {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid); err != nil {
		return nil, err
	}
	process, err := windows.OpenProcess(windows.PROCESS_VM_OPERATION|windows.PROCESS_VM_READ|windows.PROCESS_VM_WRITE, false, pid)
	if err != nil {
		return nil, err
	}
	block, err := win.VirtualAllocEx(process, blockSize)
	if err != nil {
		_ = windows.CloseHandle(process)
		return nil, err
	}
	return &iconList{hwnd: hwnd, process: process, block: block}, nil
}

// close frees the block, unless explorer can still write a late answer into it; then its 4 KB stay until explorer ends.
func (l *iconList) close() {
	if !l.late {
		_ = win.VirtualFreeEx(l.process, l.block)
	}
	_ = windows.CloseHandle(l.process)
}

// imageCenter returns the center of the image of icon i in screen pixels; after one answer that came too late it does not ask again.
func (l *iconList) imageCenter(i uintptr) (win.Point, error) {
	if l.late {
		return win.Point{}, errLate
	}
	// the list reads which rectangle to give from left.
	r := win.Rect{Left: lvirIcon}
	if err := windows.WriteProcessMemory(l.process, l.block, (*byte)(unsafe.Pointer(&r)), unsafe.Sizeof(r), nil); err != nil {
		return win.Point{}, err
	}
	ok, err := win.SendMessageTimeout(l.hwnd, lvmGetItemRect, i, l.block, sendTimeoutMs)
	if err != nil {
		l.late = true
		return win.Point{}, fmt.Errorf("LVM_GETITEMRECT: %w", err)
	}
	if ok == 0 {
		return win.Point{}, fmt.Errorf("LVM_GETITEMRECT failed for icon %d", i)
	}
	if err := windows.ReadProcessMemory(l.process, l.block, (*byte)(unsafe.Pointer(&r)), unsafe.Sizeof(r), nil); err != nil {
		return win.Point{}, err
	}
	win.MapWindowRect(l.hwnd, 0, &r)
	return center(r), nil
}

// imageCenters returns the image center of every icon in screen pixels.
// Note: a hanging explorer ends the whole read at the first timeout, not one second per icon.
func imageCenters(list uintptr) ([]win.Point, error) {
	l, err := openList(list)
	if err != nil {
		return nil, err
	}
	defer l.close()
	n, err := win.SendMessageTimeout(list, lvmGetItemCount, 0, 0, sendTimeoutMs)
	if err != nil {
		return nil, fmt.Errorf("LVM_GETITEMCOUNT: %w", err)
	}
	pts := make([]win.Point, 0, n)
	for i := range n {
		c, err := l.imageCenter(i)
		if err != nil {
			return nil, err
		}
		pts = append(pts, c)
	}
	return pts, nil
}

// center returns the center of r, rounded towards its top left.
func center(r win.Rect) win.Point {
	return win.Point{X: r.Left + (r.Right-r.Left)/2, Y: r.Top + (r.Bottom-r.Top)/2}
}
