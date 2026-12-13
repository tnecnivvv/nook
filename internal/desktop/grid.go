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

// folder flags that let explorer move icons without an event: auto arrange and align to grid.
const (
	AutoArrange   = 0x1
	fwfSnapToGrid = 0x4
)

// how many pixels below the reported point explorer draws the top of an icon image: the image edge with auto arrange off, the cell edge with it on.
const (
	imageBelowEdge = 5
	imageBelowCell = 2
)

// ErrScaling is the error of a read while explorer still reports the grid of the display scaling before the last change, which lasts until the next sign in.
var ErrScaling = errors.New("explorer still reports the grid of the previous display scaling")

// Grid is how explorer lays out the desktop icons.
type Grid struct {
	Icon    int32       // edge of an icon image in dip, as set in the view menu or with ctrl and the mouse wheel
	Cell    win.Point   // width and height of a grid cell in pixels
	Icons   []win.Point // center of every icon image in screen pixels
	Arrange uint32      // auto arrange and align to grid as folder flags; switching them moves icons without an event
}

// Read returns the grid with the image center of every icon, from explorer's image rectangles or, when those fail, from the positions it reports.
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
	if g.Icons, err = imageCenters(ListView()); err == nil {
		return g, nil
	}
	log.Printf("desktop icon rectangles, falling back to positions: %v", err)
	if g.Icons, err = icons(fv); err != nil {
		return Grid{}, err
	}
	k := (g.Icon*int32(dpi) + 48) / 96
	for i, p := range g.Icons {
		g.Icons[i] = imageCenter(p, g.Arrange&AutoArrange != 0, g.Cell.X, k)
	}
	return g, nil
}

// ReadSize returns the grid without the icon centers, which cost three calls into explorer per icon.
func ReadSize() (Grid, error) {
	fv, err := open()
	if err != nil {
		return Grid{}, err
	}
	defer fv.Release()
	g, _, err := size(fv)
	return g, err
}

// size reads the icon size, the grid cell and the arrange flags, and returns the dpi of the icon list with them.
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
	// tiles are sized and placed with these values, and a zero cell would divide by zero there.
	if g.Icon <= 0 || g.Cell.X <= 0 || g.Cell.Y <= 0 {
		return Grid{}, 0, fmt.Errorf("explorer reported icon size %d and grid cell %dx%d", g.Icon, g.Cell.X, g.Cell.Y)
	}
	return g, dpi, nil
}

// listDpi returns the dpi of explorer's icon list and fails with ErrScaling while it differs from the primary monitor, because after a change of the scaling without signing out explorer reports the old dpi and cell for hours but already draws the new grid.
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

// icons reads the point explorer reports for every icon; explorer gives them relative to its icon list, so the list's top left is added.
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

// imageCenter turns the point explorer reports for an icon into the center of its image, which is k pixels wide: the point is the top left of the image with auto arrange off and the top left of the cell with it on.
// Note: large icons from 150 % on are drawn around a center up to 12 px away from this one, because explorer reports them like a cropped image.
func imageCenter(p win.Point, arrange bool, cellW, k int32) win.Point {
	if arrange {
		return win.Point{X: p.X + (cellW-1)/2, Y: p.Y + imageBelowCell + k/2}
	}
	return win.Point{X: p.X + k/2, Y: p.Y + imageBelowEdge + k/2}
}
