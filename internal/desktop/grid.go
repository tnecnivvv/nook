package desktop

import (
	"errors"
	"fmt"
	"log"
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
	folderViewSelectAndPositionItems = 16
	folderViewGetCurrentFolderFlags  = 25
	folderViewGetItem                = 29
	folderViewGetViewModeAndIconSize = 36
)

// svgioAllView counts all items of the view, not only the selected ones.
const svgioAllView = 2

// folder flags that let explorer move icons without an event.
const (
	AutoArrange   = 0x1
	fwfSnapToGrid = 0x4
)

// pixels from the reported point down to the image: from the image edge
// with auto arrange off, from the cell edge with it on.
const (
	imageBelowEdge = 5
	imageBelowCell = 2
)

// ErrScaling is returned from a change of the scaling until the next sign in.
// Explorer reports the old grid that long.
var ErrScaling = errors.New("explorer still reports the grid of the previous display scaling")

// Grid is how explorer lays out the desktop icons.
type Grid struct {
	Icon    int32       // edge of an icon image in dip, as set in the view menu or with ctrl and the mouse wheel
	Cell    win.Point   // width and height of a grid cell in pixels
	Icons   []win.Point // center of every icon image in screen pixels
	Names   []string    // path of every icon, nil when they could not be read
	Arrange uint32      // auto arrange and align to grid as folder flags; switching them moves icons without an event
}

// Read returns the grid with the center and the path of every icon.
// Without image rectangles the centers come from the reported positions.
func Read() (Grid, error) {
	fv, err := open()
	if err != nil {
		return Grid{}, err
	}
	defer fv.Release()
	g, dpi, err := size(fv)
	if err != nil {
		return Grid{}, err
	}
	if g.Icons, err = imageCenters(ListView()); err != nil {
		log.Printf("desktop icon rectangles, falling back to positions: %v", err)
		if g.Icons, err = icons(fv); err != nil {
			return Grid{}, err
		}
		k := (g.Icon*int32(dpi) + 48) / 96
		for i, p := range g.Icons {
			g.Icons[i] = imageCenter(p, g.Arrange&AutoArrange != 0, g.Cell.X, k)
		}
	}
	if g.Names, err = names(fv); err != nil {
		log.Printf("desktop icon names: %v", err)
	}
	// an icon came or went between the two reads.
	if len(g.Names) != len(g.Icons) {
		g.Names = nil
	}
	return g, nil
}

// ReadSize returns the grid without icons, which cost several calls each.
func ReadSize() (Grid, error) {
	fv, err := open()
	if err != nil {
		return Grid{}, err
	}
	defer fv.Release()
	g, _, err := size(fv)
	return g, err
}

// size reads the grid without icons and returns the dpi of the icon list.
func size(fv *com.Object) (Grid, uint32, error) {
	dpi, err := listDpi()
	if err != nil {
		return Grid{}, 0, err
	}
	var g Grid
	var mode int32
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewGetViewModeAndIconSize], uintptr(unsafe.Pointer(fv)), uintptr(unsafe.Pointer(&mode)), uintptr(unsafe.Pointer(&g.Icon)))
	if err := com.Check("GetViewModeAndIconSize", hr); err != nil {
		return Grid{}, 0, err
	}
	hr, _, _ = syscall.SyscallN(fv.Vtbl[folderViewGetSpacing], uintptr(unsafe.Pointer(fv)), uintptr(unsafe.Pointer(&g.Cell)))
	if err := com.Check("GetSpacing", hr); err != nil {
		return Grid{}, 0, err
	}
	var flags uint32
	hr, _, _ = syscall.SyscallN(fv.Vtbl[folderViewGetCurrentFolderFlags], uintptr(unsafe.Pointer(fv)), uintptr(unsafe.Pointer(&flags)))
	if err := com.Check("GetCurrentFolderFlags", hr); err != nil {
		return Grid{}, 0, err
	}
	g.Arrange = flags & (AutoArrange | fwfSnapToGrid)
	// a zero cell would divide by zero later.
	if g.Icon <= 0 || g.Cell.X <= 0 || g.Cell.Y <= 0 {
		return Grid{}, 0, fmt.Errorf("explorer reported icon size %d and grid cell %dx%d", g.Icon, g.Cell.X, g.Cell.Y)
	}
	return g, dpi, nil
}

// listDpi returns the dpi of the icon list, ErrScaling when it is outdated.
func listDpi() (uint32, error) {
	list := ListView()
	if list == 0 {
		return 0, errors.New("explorer has no desktop icon list")
	}
	primary, err := win.DpiForMonitor(win.MonitorFromPoint(win.Point{}, win.MonitorDefaultToPrimary))
	if err != nil {
		return 0, err
	}
	if dpi := win.GetDpiForWindow(list); dpi != primary {
		return 0, fmt.Errorf("%w: icon list dpi %d, primary monitor %d", ErrScaling, dpi, primary)
	}
	return primary, nil
}

// icons reads the point explorer reports for every icon, in screen pixels.
func icons(fv *com.Object) ([]win.Point, error) {
	list, err := win.GetWindowRect(ListView())
	if err != nil {
		return nil, err
	}
	n, err := itemCount(fv)
	if err != nil {
		return nil, err
	}
	pts := make([]win.Point, 0, n)
	for i := range n {
		id, err := itemID(fv, i)
		if err != nil {
			return nil, err
		}
		p, err := position(fv, id)
		windows.CoTaskMemFree(id)
		if err != nil {
			return nil, err
		}
		pts = append(pts, win.Point{X: list.Left + p.X, Y: list.Top + p.Y})
	}
	return pts, nil
}

func itemCount(fv *com.Object) (int32, error) {
	var n int32
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewItemCount], uintptr(unsafe.Pointer(fv)), svgioAllView, uintptr(unsafe.Pointer(&n)))
	return n, com.Check("ItemCount", hr)
}

// itemID returns the shell id of icon i, which the caller frees with CoTaskMemFree.
func itemID(fv *com.Object, i int32) (unsafe.Pointer, error) {
	var id unsafe.Pointer
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewItem], uintptr(unsafe.Pointer(fv)), uintptr(i), uintptr(unsafe.Pointer(&id)))
	return id, com.Check("Item", hr)
}

// position returns the point explorer reports for an icon, relative to its icon list.
func position(fv *com.Object, id unsafe.Pointer) (win.Point, error) {
	var p win.Point
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewGetItemPosition], uintptr(unsafe.Pointer(fv)), uintptr(id), uintptr(unsafe.Pointer(&p)))
	return p, com.Check("GetItemPosition", hr)
}

// imageCenter turns the reported point into the center of a k pixels wide image.
// The point is the top left of the image, with auto arrange that of the cell.
// Note: from 150 % on it is up to 12 px off for large icons.
func imageCenter(p win.Point, arrange bool, cellW, k int32) win.Point {
	if arrange {
		return win.Point{X: p.X + (cellW-1)/2, Y: p.Y + imageBelowCell + k/2}
	}
	return win.Point{X: p.X + k/2, Y: p.Y + imageBelowEdge + k/2}
}
