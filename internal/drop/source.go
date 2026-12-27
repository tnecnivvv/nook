package drop

import (
	"log"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

const (
	dragDrop       = 0x40100 // DRAGDROP_S_DROP
	dragCancel     = 0x40101 // DRAGDROP_S_CANCEL
	defaultCursors = 0x40102 // DRAGDROP_S_USEDEFAULTCURSORS

	keyLeft  = 1 // MK_LBUTTON
	keyRight = 2 // MK_RBUTTON

	itemBindToHandler = 3 // vtable slot of IShellItem
)

var (
	procDoDragDrop = ole32.NewProc("DoDragDrop")

	iidDropSource  = windows.GUID{Data1: 0x00000121, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidDataObject  = windows.GUID{Data1: 0x0000010e, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellItem   = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
	bhidDataObject = windows.GUID{Data1: 0xb8c0bd9f, Data2: 0xed24, Data3: 0x455c, Data4: [8]byte{0x83, 0xe6, 0xd5, 0x39, 0x0c, 0x4f, 0xe8, 0xc4}}
)

// source is the IDropSource of one drag.
type source struct {
	vtbl      *[5]uintptr // windows expects it first
	refs      int32
	cancelled bool
	released  bool // the left button was let go
	where     Release
	mine      func(Release) bool // whether nook acts on the release itself
}

// Release is where the left button was let go.
type Release struct {
	At     win.Point
	Window uintptr // the window there, before it heard that the drag is over
}

var (
	// sourceTable is made once, go allows only a limited number of callbacks.
	sourceTable = [5]uintptr{
		windows.NewCallback(querySource),
		windows.NewCallback(addSourceRef),
		windows.NewCallback(releaseSource),
		windows.NewCallback(queryContinue),
		windows.NewCallback(giveFeedback),
	}
	// sources keeps them in memory until windows has let go of them too.
	sources = map[*source]*runtime.Pinner{}
	// dragged is the source of the running drag, or nil.
	dragged *source
)

// Out drags a file out of nook and returns once the drag is over.
// It reports where the button was let go; ok is false for a cancelled drag.
// mine runs on the release: with true windows hears of a cancelled drag, with
// false the window there gets the file and Out waits for it.
// Note: links are not allowed, they would point into the folder of the stack.
func Out(path string, pic *Picture, mine func(Release) bool) (r Release, ok bool, err error) {
	data, err := dataObject(path)
	if err != nil {
		return r, false, err
	}
	defer data.Release()
	if pic != nil {
		if err := pic.hang(data); err != nil {
			log.Printf("drag picture: %v", err)
		}
	}
	s := newSource()
	s.mine = mine
	defer releaseSource(s)
	dragged = s
	defer func() { dragged = nil }()
	var effect uint32
	hr, _, _ := procDoDragDrop.Call(uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(s)), effectCopy|effectMove, uintptr(unsafe.Pointer(&effect)))
	if err := com.Check("DoDragDrop", hr); err != nil {
		return r, false, err
	}
	return s.where, s.released, nil
}

// Cancel ends the running drag of [Out] with the next message, if there is one.
func Cancel() {
	if dragged != nil {
		dragged.cancelled = true
	}
}

// dataObject returns what explorer would drag for a file.
func dataObject(path string) (*com.Object, error) {
	item, err := win.ShellItem(path, &iidShellItem)
	if err != nil {
		return nil, err
	}
	defer item.Release()
	var data *com.Object
	hr, _, _ := syscall.SyscallN(item.Vtbl[itemBindToHandler], uintptr(unsafe.Pointer(item)), 0, uintptr(unsafe.Pointer(&bhidDataObject)), uintptr(unsafe.Pointer(&iidDataObject)), uintptr(unsafe.Pointer(&data)))
	if err := com.Check("BindToHandler", hr); err != nil {
		return nil, err
	}
	return data, nil
}

// newSource returns a source with one reference.
func newSource() *source {
	s := &source{vtbl: &sourceTable, refs: 1}
	p := new(runtime.Pinner)
	p.Pin(s)
	sources[s] = p
	return s
}

func querySource(s *source, iid *windows.GUID, out **source) uintptr {
	if *iid != iidUnknown && *iid != iidDropSource {
		*out = nil
		return eNoInterface
	}
	addSourceRef(s)
	*out = s
	return 0
}

func addSourceRef(s *source) uintptr {
	s.refs++
	return uintptr(s.refs)
}

func releaseSource(s *source) uintptr {
	s.refs--
	if s.refs == 0 {
		sources[s].Unpin()
		delete(sources, s)
	}
	return uintptr(s.refs)
}

// queryContinue ends the drag and decides who acts on a release.
func queryContinue(s *source, escape, keys uintptr) uintptr {
	if s.cancelled || uint32(escape) != 0 || keys&keyRight != 0 {
		return dragCancel
	}
	if keys&keyLeft != 0 {
		return 0
	}
	p, err := win.GetCursorPos()
	if err != nil {
		return dragCancel
	}
	s.where, s.released = Release{At: p, Window: win.WindowFromPoint(p)}, true
	if s.mine(s.where) {
		return dragCancel
	}
	return dragDrop
}

func giveFeedback(s *source, effect uintptr) uintptr { return defaultCursors }
