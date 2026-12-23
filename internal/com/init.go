package com

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

var (
	procOleInitialize   = ole32.NewProc("OleInitialize")
	procOleUninitialize = ole32.NewProc("OleUninitialize")
)

// sFalse is the hresult for a thread that already joined the apartment.
const sFalse = syscall.Errno(1)

// Init joins the calling thread to a single threaded apartment.
// Lock the thread first and call Uninit when done.
func Init() error {
	err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE)
	if err != nil && !errors.Is(err, sFalse) {
		return err
	}
	return nil
}

// Uninit leaves the apartment again.
func Uninit() {
	windows.CoUninitialize()
}

// InitOle is Init with drag and drop; call UninitOle when done.
func InitOle() error {
	hr, _, _ := procOleInitialize.Call(0)
	return Check("OleInitialize", hr)
}

// UninitOle ends InitOle.
func UninitOle() {
	_, _, _ = procOleUninitialize.Call()
}
