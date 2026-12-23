package drop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

var (
	clsidDragDropHelper = windows.GUID{Data1: 0x4657278a, Data2: 0x411b, Data3: 0x11d2, Data4: [8]byte{0x83, 0x9a, 0x00, 0xc0, 0x4f, 0xd9, 0x18, 0xd0}}
	iidDropTargetHelper = windows.GUID{Data1: 0x4657278b, Data2: 0x411b, Data3: 0x11d2, Data4: [8]byte{0x83, 0x9a, 0x00, 0xc0, 0x4f, 0xd9, 0x18, 0xd0}}
)

// vtable slots of IDropTargetHelper.
const (
	helperDragEnter = 3
	helperDragLeave = 4
	helperDragOver  = 5
	helperDrop      = 6
)

// enterImage starts drawing the dragged icons at the mouse.
// Note: without the windows helper the drag works, only the icons are missing.
func (t *target) enterImage(data *com.Object, p win.Point, effect uint32) {
	t.closeImage()
	h, err := com.Create(&clsidDragDropHelper, &iidDropTargetHelper)
	if err != nil {
		return
	}
	t.image = h
	_, _, _ = syscall.SyscallN(h.Vtbl[helperDragEnter], uintptr(unsafe.Pointer(h)), t.hwnd, uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(&p)), uintptr(effect))
}

func (t *target) moveImage(p win.Point, effect uint32) {
	if t.image != nil {
		_, _, _ = syscall.SyscallN(t.image.Vtbl[helperDragOver], uintptr(unsafe.Pointer(t.image)), uintptr(unsafe.Pointer(&p)), uintptr(effect))
	}
}

func (t *target) leaveImage() {
	if t.image != nil {
		_, _, _ = syscall.SyscallN(t.image.Vtbl[helperDragLeave], uintptr(unsafe.Pointer(t.image)))
	}
	t.closeImage()
}

// endImage takes the icons away after a drop.
func (t *target) endImage(data *com.Object, p win.Point) {
	if t.image != nil {
		_, _, _ = syscall.SyscallN(t.image.Vtbl[helperDrop], uintptr(unsafe.Pointer(t.image)), uintptr(unsafe.Pointer(data)), uintptr(unsafe.Pointer(&p)), effectNone)
	}
	t.closeImage()
}

// closeImage frees the helper, so nothing stays in memory between drags.
func (t *target) closeImage() {
	t.image.Release()
	t.image = nil
}
