// Package d2d wraps the direct2d and directwrite calls nook draws with.
package d2d

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Note: methods are called through the vtable with syscall.SyscallN, which passes float arguments correctly only on amd64 and only from the fifth argument on.

// object is a com object: its first word points to the table of its methods.
type object struct{ vtbl *[256]uintptr }

// release calls IUnknown::Release.
func (o *object) release() {
	if o != nil {
		_, _, _ = syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o)))
	}
}

// check turns a failed hresult into an error.
func check(name string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s failed with hresult 0x%08X", name, uint32(hr))
	}
	return nil
}
