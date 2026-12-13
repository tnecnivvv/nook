package win

import (
	"errors"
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
	fileOpDeleteItem = 18
	fileOpPerform    = 21
	fileOpAborted    = 22
)

// recycleFlags move files to the recycle bin without any question, progress or error window.
const recycleFlags = fofxRecycleOnDelete | fofNoConfirmation | fofNoErrorUI | fofSilent

// Recycle moves a file to the recycle bin and waits until it is there; it shows nothing.
// Note: when the recycle bin is turned off for the drive, windows deletes the file for good, like explorer does.
func Recycle(path string) error {
	done := make(chan error, 1)
	// a thread of its own, because com would handle window messages of the calling thread in the middle of the delete.
	go func() {
		runtime.LockOSThread()
		err := com.Init()
		if err == nil {
			err = recycle(path)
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
	op, err := com.Create(&clsidFileOperation, &iidFileOperation)
	if err != nil {
		return err
	}
	defer op.Release()
	this := uintptr(unsafe.Pointer(op))
	hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpSetFlags], this, recycleFlags)
	if err := com.Check("SetOperationFlags", hr); err != nil {
		return err
	}
	hr, _, _ = syscall.SyscallN(op.Vtbl[fileOpDeleteItem], this, uintptr(unsafe.Pointer(item)), 0)
	if err := com.Check("DeleteItem", hr); err != nil {
		return err
	}
	hr, _, _ = syscall.SyscallN(op.Vtbl[fileOpPerform], this)
	if err := com.Check("PerformOperations", hr); err != nil {
		return err
	}
	// PerformOperations reports success even when the file was skipped.
	var aborted int32
	hr, _, _ = syscall.SyscallN(op.Vtbl[fileOpAborted], this, uintptr(unsafe.Pointer(&aborted)))
	if err := com.Check("GetAnyOperationsAborted", hr); err != nil {
		return err
	}
	if aborted != 0 {
		return errors.New("windows did not move the file to the recycle bin")
	}
	return nil
}
