package win

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// ErrStopped is returned by MoveInto when the admin question was declined.
// Note: windows reports a move it stopped by itself the same way.
var ErrStopped = errors.New("the move was declined or stopped")

// hresults of PerformOperations for a question the user declined.
const (
	hrCancelled     = 0x800704C7
	hrUserCancelled = 0x80270000
)

// moveFlags show only the admin question and never replace a file.
const moveFlags = fofRenameOnCollision | fofNoConfirmation | fofNoErrorUI | fofSilent | fofxShowElevationPrompt

// MoveInto moves files into dir under new names and waits for the end.
// windows asks once for admin rights when one needs them, in front of owner.
// Note: after an error some files can have moved already.
func MoveInto(owner uintptr, dir string, paths, names []string) error {
	return onShellThread(func() error { return moveInto(owner, dir, paths, names) })
}

func moveInto(owner uintptr, dir string, paths, names []string) error {
	op, err := newFileOp(moveFlags)
	if err != nil {
		return err
	}
	defer op.Release()
	this := uintptr(unsafe.Pointer(op))
	if owner != 0 {
		hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpSetOwner], this, owner)
		if err := com.Check("SetOwnerWindow", hr); err != nil {
			return err
		}
	}
	to, err := ShellItem(dir, &iidShellItem)
	if err != nil {
		return err
	}
	defer to.Release()
	for i, path := range paths {
		if err := queueMove(op, to, path, names[i]); err != nil {
			return err
		}
	}
	return perform(op)
}

// queueMove adds one file to op, which moves it in perform.
func queueMove(op, to *com.Object, path, name string) error {
	item, err := ShellItem(path, &iidShellItem)
	if err != nil {
		return err
	}
	defer item.Release()
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	hr, _, _ := syscall.SyscallN(op.Vtbl[fileOpMoveItem], uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(item)), uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(n)), 0)
	return com.Check("MoveItem", hr)
}
