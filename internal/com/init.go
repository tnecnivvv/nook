package com

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

// sFalse is the hresult for a thread that already joined the apartment.
const sFalse = syscall.Errno(1)

// Init joins the calling thread to a single threaded apartment, which shell objects need; lock the thread first and call Uninit when done.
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
