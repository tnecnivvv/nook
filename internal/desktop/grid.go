package desktop

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// vtable indexes of IFolderView2.
const (
	folderViewItem                   = 6
	folderViewItemCount              = 7
	folderViewGetItemPosition        = 11
	folderViewGetSpacing             = 12
	folderViewGetViewModeAndIconSize = 36
)

// svgioAllView counts all items of the view, not only the selected ones.
const svgioAllView = 2

// Grid is how explorer lays out the desktop icons.
type Grid struct {
	Icon  int32       // edge of an icon image in dip, as set in the view menu or with ctrl and the mouse wheel
	Cell  win.Point   // width and height of a grid cell in pixels
	Icons []win.Point // grid point of every icon in screen pixels: the left edge of its image and the top of its cell
}

// Read returns the grid with the position of every icon.
func Read() (Grid, error) {
	fv, err := open()
	if err != nil {
		return Grid{}, err
	}
	defer fv.Release()
	g, err := size(fv)
	if err != nil {
		return Grid{}, err
	}
	if g.Icons, err = icons(fv); err != nil {
		return Grid{}, err
	}
	return g, nil
}

// ReadSize returns the grid without the icon positions, which cost two calls into explorer per icon.
func ReadSize() (Grid, error) {
	fv, err := open()
	if err != nil {
		return Grid{}, err
	}
	defer fv.Release()
	return size(fv)
}

// size reads the icon size and the grid cell.
func size(fv *com.Object) (Grid, error) {
	var g Grid
	var mode int32
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewGetViewModeAndIconSize], uintptr(unsafe.Pointer(fv)), uintptr(unsafe.Pointer(&mode)), uintptr(unsafe.Pointer(&g.Icon)))
	if err := com.Check("GetViewModeAndIconSize", hr); err != nil {
		return Grid{}, err
	}
	hr, _, _ = syscall.SyscallN(fv.Vtbl[folderViewGetSpacing], uintptr(unsafe.Pointer(fv)), uintptr(unsafe.Pointer(&g.Cell)))
	if err := com.Check("GetSpacing", hr); err != nil {
		return Grid{}, err
	}
	// tiles are sized and placed with these values, and a zero cell would divide by zero there.
	if g.Icon <= 0 || g.Cell.X <= 0 || g.Cell.Y <= 0 {
		return Grid{}, fmt.Errorf("explorer reported icon size %d and grid cell %dx%d", g.Icon, g.Cell.X, g.Cell.Y)
	}
	return g, nil
}

// icons reads the grid point of every icon; explorer gives them relative to its icon list, so the list's top left is added.
func icons(fv *com.Object) ([]win.Point, error) {
	list, err := win.GetWindowRect(ListView())
	if err != nil {
		return nil, err
	}
	var n int32
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewItemCount], uintptr(unsafe.Pointer(fv)), svgioAllView, uintptr(unsafe.Pointer(&n)))
	if err := com.Check("ItemCount", hr); err != nil {
		return nil, err
	}
	pts := make([]win.Point, 0, n)
	for i := range n {
		var pidl unsafe.Pointer
		hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewItem], uintptr(unsafe.Pointer(fv)), uintptr(i), uintptr(unsafe.Pointer(&pidl)))
		if err := com.Check("Item", hr); err != nil {
			return nil, err
		}
		var p win.Point
		hr, _, _ = syscall.SyscallN(fv.Vtbl[folderViewGetItemPosition], uintptr(unsafe.Pointer(fv)), uintptr(pidl), uintptr(unsafe.Pointer(&p)))
		windows.CoTaskMemFree(pidl)
		if err := com.Check("GetItemPosition", hr); err != nil {
			return nil, err
		}
		pts = append(pts, win.Point{X: list.Left + p.X, Y: list.Top + p.Y})
	}
	return pts, nil
}
