package desktop

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// svsiMoveOnly moves an icon without touching the selection or the focus.
const svsiMoveOnly = 0x80 | 0x80000000

// Place is a file on the desktop and where the center of its icon goes.
type Place struct {
	Path   string
	Center win.Point
}

// PlaceIcons moves icons and returns the places explorer has no icon for yet.
// When explorer can't be reached, these are all of them.
func PlaceIcons(places []Place) ([]Place, error) {
	fv, err := open()
	if err != nil {
		return places, err
	}
	defer fv.Release()
	files, err := names(fv)
	if err != nil {
		return places, err
	}
	list, err := openList(ListView())
	if err != nil {
		return places, err
	}
	defer list.close()
	var missing []Place
	var errs []error
	for _, p := range places {
		i := slices.IndexFunc(files, func(f string) bool { return strings.EqualFold(f, p.Path) })
		if i < 0 {
			missing = append(missing, p)
			continue
		}
		if err := place(fv, list, int32(i), p.Center); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Path, err))
		}
	}
	return missing, errors.Join(errs...)
}

// place moves icon i until the center of its image is at c.
// On a monitor with another scaling it needs a second move.
func place(fv *com.Object, list *iconList, i int32, c win.Point) error {
	id, err := itemID(fv, i)
	if err != nil {
		return err
	}
	defer windows.CoTaskMemFree(id)
	p, err := position(fv, id)
	if err != nil {
		return err
	}
	for range 2 {
		at, err := list.imageCenter(uintptr(i))
		if err != nil {
			return err
		}
		if at == c {
			return nil
		}
		p = win.Point{X: p.X + c.X - at.X, Y: p.Y + c.Y - at.Y}
		hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewSelectAndPositionItems], uintptr(unsafe.Pointer(fv)), 1, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&p)), svsiMoveOnly)
		if err := com.Check("SelectAndPositionItems", hr); err != nil {
			return err
		}
	}
	return nil
}
