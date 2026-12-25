package com

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	oleaut32 = windows.NewLazySystemDLL("oleaut32.dll")

	procSysAllocString = oleaut32.NewProc("SysAllocString")
	procSysFreeString  = oleaut32.NewProc("SysFreeString")
)

// BSTR is a com string, made with [NewBSTR] and freed with Free.
type BSTR uintptr

// NewBSTR copies s into a new com string.
func NewBSTR(s string) (BSTR, error) {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return 0, err
	}
	b, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(p)))
	if b == 0 {
		return 0, errors.New("SysAllocString is out of memory")
	}
	return BSTR(b), nil
}

// Free releases the string.
func (b BSTR) Free() { _, _, _ = procSysFreeString.Call(uintptr(b)) }
