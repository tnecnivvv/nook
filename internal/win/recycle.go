package win

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

var (
	clsidFileOperation = windows.GUID{Data1: 0x3ad05575, Data2: 0x8857, Data3: 0x4850, Data4: [8]byte{0x92, 0x77, 0x11, 0xb8, 0x5b, 0xdb, 0x8e, 0x09}}
	iidFileOperation   = windows.GUID{Data1: 0x947aab5f, Data2: 0x0a5c, Data3: 0x4c13, Data4: [8]byte{0xb4, 0xd6, 0x4b, 0xf7, 0x83, 0x6f, 0xc9, 0xf8}}
	iidShellItem       = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

// vtable slots of IFileOperation.
const (
	fileOpSetFlags   = 5
	fileOpSetOwner   = 9
	fileOpMoveItem   = 14
	fileOpDeleteItem = 18
	fileOpPerform    = 21
	fileOpAborted    = 22
)

// recycleFlags move files to the recycle bin without any question, progress or error window.
const recycleFlags = fofxRecycleOnDelete | fofNoConfirmation | fofNoErrorUI | fofSilent

// Recycle moves a file to the recycle bin and waits until it is there; it shows nothing.
// Note: when the recycle bin is turned off for the drive, windows deletes the file for good, like explorer does.
func Recycle(path string) error {
	return onShellThread(func() error { return recycle(path) })
}

// onShellThread runs f on a new thread with com and waits for it.
// On the calling thread com would handle window messages in the middle of f.
func onShellThread(f func() error) error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		err := com.Init()
		if err == nil {
			err = f()
			com.Uninit()
		}
		done <- err
	}()
	return <-done
}

func recycle(path string) error {
	item, err := ShellItem(path, &iidShellItem)
	if err != nil {
		return err
	}
	defer item.Release()
	op, err := newFileOp(recycleFlags)
	if err != nil {
		return err
	}
	defer op.Release()
	hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpDeleteItem], uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(item)), 0)
	if err := com.Check("DeleteItem", hr); err != nil {
		return err
	}
	return perform(op)
}

// newFileOp creates an IFileOperation with flags.
func newFileOp(flags uintptr) (*com.Object, error) {
	op, err := com.Create(&clsidFileOperation, &iidFileOperation)
	if err != nil {
		return nil, err
	}
	hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpSetFlags], uintptr(unsafe.Pointer(op)), flags)
	if err := com.Check("SetOperationFlags", hr); err != nil {
		op.Release()
		return nil, err
	}
	return op, nil
}

// perform runs what is queued in op.
func perform(op *com.Object) error {
	this := uintptr(unsafe.Pointer(op))
	hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpPerform], this)
	if code := uint32(hr); code == hrCancelled || code == hrUserCancelled {
		return ErrStopped
	}
	if err := com.Check("PerformOperations", hr); err != nil {
		return err
	}
	// PerformOperations reports success even when a file was skipped.
	var aborted int32
	hr, _, _ = syscall.SyscallN(op.Vtbl[fileOpAborted], this, uintptr(unsafe.Pointer(&aborted)))
	if err := com.Check("GetAnyOperationsAborted", hr); err != nil {
		return err
	}
	if aborted != 0 {
		return ErrStopped
	}
	return nil
}
