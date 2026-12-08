// Package com holds the few com helpers nook needs to call windows objects through their vtable.
package com

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Object is a com object: its first word points to the table of its methods.
type Object struct{ Vtbl *[256]uintptr }

// Release calls IUnknown::Release.
func (o *Object) Release() {
	if o != nil {
		_, _, _ = syscall.SyscallN(o.Vtbl[2], uintptr(unsafe.Pointer(o)))
	}
}

// Check turns a failed hresult into an error.
func Check(name string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s failed with hresult 0x%08X", name, uint32(hr))
	}
	return nil
}
