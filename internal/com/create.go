package com

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32 = windows.NewLazySystemDLL("ole32.dll")

	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
)

// clsctxAll lets com run the object in this process or in another one, like explorer's shell windows.
const clsctxAll = 0x17

// vtI4 marks a Variant that holds a 4 byte integer.
const vtI4 = 3

// Variant is the com VARIANT, 24 bytes on 64 bit windows; the zero Variant is the empty one.
type Variant struct {
	Type uint16
	_    [3]uint16
	Val  int64
	_    int64
}

// Int returns a Variant that holds the 4 byte integer v.
func Int(v int32) Variant {
	return Variant{Type: vtI4, Val: int64(v)}
}

// Create makes a new object of class clsid and returns its interface iid.
func Create(clsid, iid *windows.GUID) (*Object, error) {
	var o *Object
	hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(clsid)), 0, clsctxAll, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&o)))
	if err := Check("CoCreateInstance", hr); err != nil {
		return nil, err
	}
	return o, nil
}
