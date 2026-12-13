package desktop

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// shellItemGetDisplayName is the vtable slot of IShellItem for the path.
const shellItemGetDisplayName = 5

// sigdnFileSysPath asks a shell item for its path on disk.
const sigdnFileSysPath = 0x80058000

// svsiMoveOnly moves an icon and leaves the selection and the focus on the desktop alone.
const svsiMoveOnly = 0x80 | 0x80000000

var iidShellItem = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}

// Place is a file on the desktop and where the center of its icon image goes, in screen pixels.
type Place struct {
	Path   string
	Center win.Point
}

// PlaceIcons moves icons on the desktop and returns the places whose files explorer does not show yet; when explorer can't be reached, these are all of them.
func PlaceIcons(places []Place) ([]Place, error) {
	fv, err := open()
	if err != nil {
		return places, err
	}
	defer fv.Release()
	index, err := paths(fv)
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
		i, ok := index[strings.ToLower(p.Path)]
		if !ok {
			missing = append(missing, p)
			continue
		}
		if err := place(fv, list, i, p.Center); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Path, err))
		}
	}
	return missing, errors.Join(errs...)
}

// place moves icon i until the center of its image is at c; a second move corrects the first when the image is drawn at another size on the monitor it came to.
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

// paths maps the lowercase path of every file on the desktop to the index of its icon; icons without a file, like the recycle bin, are left out.
func paths(fv *com.Object) (map[string]int32, error) {
	n, err := itemCount(fv)
	if err != nil {
		return nil, err
	}
	index := make(map[string]int32, n)
	for i := range n {
		if p, ok := path(fv, i); ok {
			index[strings.ToLower(p)] = i
		}
	}
	return index, nil
}

func path(fv *com.Object, i int32) (string, bool) {
	var item *com.Object
	hr, _, _ := syscall.SyscallN(fv.Vtbl[folderViewGetItem], uintptr(unsafe.Pointer(fv)), uintptr(i), uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	if int32(hr) < 0 || item == nil {
		return "", false
	}
	defer item.Release()
	var s *uint16
	if hr, _, _ := syscall.SyscallN(item.Vtbl[shellItemGetDisplayName], uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&s))); int32(hr) < 0 {
		return "", false
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(s))
	return windows.UTF16PtrToString(s), true
}
