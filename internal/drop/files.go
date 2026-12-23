package drop

import (
	"encoding/binary"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

const (
	cfHDrop       = 15
	aspectContent = 1
	tymedHGlobal  = 1

	dataGetData = 3 // vtable slot of IDataObject
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalSize       = kernel32.NewProc("GlobalSize")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procReleaseStgMedium = ole32.NewProc("ReleaseStgMedium")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

// formatEtc is FORMATETC.
type formatEtc struct {
	format uint16
	device uintptr
	aspect uint32
	index  int32
	tymed  uint32
}

// stgMedium is STGMEDIUM.
type stgMedium struct {
	tymed  uint32
	handle uintptr
	owner  uintptr
}

// filesOf returns the paths in a dragged data object, nil without files.
func filesOf(data *com.Object) []string {
	if data == nil {
		return nil
	}
	f := formatEtc{format: cfHDrop, aspect: aspectContent, index: -1, tymed: tymedHGlobal}
	var m stgMedium
	hr, _, _ := syscall.SyscallN(data.Vtbl[dataGetData], uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&m)))
	if hr != 0 {
		return nil
	}
	defer func() { _, _, _ = procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&m))) }()
	if m.tymed != tymedHGlobal {
		return nil
	}
	return parse(global(m.handle))
}

// global copies a global memory block.
func global(h uintptr) []byte {
	size, _, _ := procGlobalSize.Call(h)
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 || size == 0 {
		return nil
	}
	defer func() { _, _, _ = procGlobalUnlock.Call(h) }()
	b := make([]byte, size)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&b[0])), p, size)
	return b
}

// headerSize is the size of DROPFILES, which stands before the paths.
const headerSize = 20

// parse reads the paths of a CF_HDROP block, nil when it is broken.
func parse(b []byte) []string {
	if len(b) < headerSize {
		return nil
	}
	at, wide := binary.LittleEndian.Uint32(b), binary.LittleEndian.Uint32(b[16:])
	if wide == 0 || at < headerSize || uint64(at) > uint64(len(b)) {
		return nil
	}
	var files []string
	var path []uint16
	for b = b[at:]; len(b) >= 2; b = b[2:] {
		c := binary.LittleEndian.Uint16(b)
		switch {
		case c != 0:
			path = append(path, c)
		case len(path) == 0:
			// an empty path ends the list.
			return files
		default:
			files = append(files, windows.UTF16ToString(path))
			path = path[:0]
		}
	}
	return nil
}
