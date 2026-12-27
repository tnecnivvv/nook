// Package drop lets windows of nook take files dragged from explorer.
package drop

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// Handler is what a window does with files dragged onto it.
type Handler interface {
	// DragEnter reports whether the window takes the files.
	DragEnter(files []string) bool
	// DragLeave runs when files it takes are gone again without a drop.
	DragLeave()
	// Dropped runs when they are let go; explorer waits until it returns.
	Dropped(files []string)
}

const (
	effectNone = 0
	effectCopy = 1
	effectMove = 2

	eNoInterface = 0x80004002
)

var (
	ole32 = windows.NewLazySystemDLL("ole32.dll")

	procRegisterDragDrop = ole32.NewProc("RegisterDragDrop")
	procRevokeDragDrop   = ole32.NewProc("RevokeDragDrop")

	iidUnknown    = windows.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidDropTarget = windows.GUID{Data1: 0x00000122, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// target is the IDropTarget of one window.
type target struct {
	vtbl    *[7]uintptr // windows expects it first
	refs    int32
	hwnd    uintptr
	handler Handler
	files   []string    // the dragged files while the window takes them
	image   *com.Object // draws the dragged icons at the mouse
}

var (
	// vtable is made once, go allows only a limited number of callbacks.
	vtable = [7]uintptr{
		windows.NewCallback(queryInterface),
		windows.NewCallback(addRef),
		windows.NewCallback(release),
		windows.NewCallback(dragEnter),
		windows.NewCallback(dragOver),
		windows.NewCallback(dragLeave),
		windows.NewCallback(dropped),
	}
	// targets finds the target of a window.
	targets = map[uintptr]*target{}
	// live keeps targets in memory until windows has let go of them too.
	live = map[*target]*runtime.Pinner{}
)

// Register makes hwnd take drops; the thread needs [com.InitOle].
func Register(hwnd uintptr, h Handler) error {
	t := newTarget(hwnd, h)
	hr, _, _ := procRegisterDragDrop.Call(hwnd, uintptr(unsafe.Pointer(t)))
	if err := com.Check("RegisterDragDrop", hr); err != nil {
		release(t)
		return err
	}
	targets[hwnd] = t
	return nil
}

// Revoke ends Register; call it before the window is destroyed.
func Revoke(hwnd uintptr) {
	t := targets[hwnd]
	if t == nil {
		return
	}
	delete(targets, hwnd)
	_, _, _ = procRevokeDragDrop.Call(hwnd)
	// a drag still over the window can call the target once more.
	t.handler, t.files = nil, nil
	t.closeImage()
	release(t)
}

// newTarget returns a target with one reference.
func newTarget(hwnd uintptr, h Handler) *target {
	t := &target{vtbl: &vtable, refs: 1, hwnd: hwnd, handler: h}
	p := new(runtime.Pinner)
	p.Pin(t)
	live[t] = p
	return t
}

func queryInterface(t *target, iid *windows.GUID, out **target) uintptr {
	if *iid != iidUnknown && *iid != iidDropTarget {
		*out = nil
		return eNoInterface
	}
	addRef(t)
	*out = t
	return 0
}

func addRef(t *target) uintptr {
	t.refs++
	return uintptr(t.refs)
}

func release(t *target) uintptr {
	t.refs--
	if t.refs == 0 {
		live[t].Unpin()
		delete(live, t)
	}
	return uintptr(t.refs)
}

func dragEnter(t *target, data *com.Object, keys, pt uintptr, effect *uint32) uintptr {
	t.files = nil
	files := filesOf(data)
	if t.handler != nil && *effect&effectMove != 0 && len(files) > 0 && t.handler.DragEnter(files) {
		t.files = files
	}
	*effect = t.effect()
	t.enterImage(data, unpack(pt), *effect)
	return 0
}

func dragOver(t *target, keys, pt uintptr, effect *uint32) uintptr {
	*effect = t.effect()
	t.moveImage(unpack(pt), *effect)
	return 0
}

func dragLeave(t *target) uintptr {
	if t.files != nil {
		t.files = nil
		t.handler.DragLeave()
	}
	t.leaveImage()
	return 0
}

// dropped answers "nothing done", so explorer moves and deletes no file.
func dropped(t *target, data *com.Object, keys, pt uintptr, effect *uint32) uintptr {
	files := t.files
	t.files = nil
	if files != nil {
		t.handler.Dropped(files)
	}
	*effect = effectNone
	t.endImage(data, unpack(pt))
	return 0
}

// effect is what the mouse shows: a move or the forbidden sign.
func (t *target) effect() uint32 {
	if t.files == nil {
		return effectNone
	}
	return effectMove
}

// unpack splits the POINTL that windows passes by value in one register.
func unpack(pt uintptr) win.Point {
	return win.Point{X: int32(uint32(pt)), Y: int32(uint32(pt >> 32))}
}
