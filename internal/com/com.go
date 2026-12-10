// Package com holds the few com helpers nook needs to call windows objects through their vtable.
package com

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Object is a com object: its first word points to the table of its methods.
type Object struct{ Vtbl *[256]uintptr }

// Query calls IUnknown::QueryInterface and returns the interface iid of the same object.
func (o *Object) Query(iid *windows.GUID) (*Object, error) {
	var q *Object
	hr, _, _ := syscall.SyscallN(o.Vtbl[0], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&q)))
	if err := Check("QueryInterface", hr); err != nil {
		return nil, err
	}
	return q, nil
}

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
