package app

import (
	"errors"

	"golang.org/x/sys/windows"
)

// mutexName is per user session because of the local prefix.
const mutexName = `Local\Nook.SingleInstance`

// held keeps the mutex handle open until the process ends, windows then releases it.
var held windows.Handle

// Acquire reports whether this is the only nook in the session.
func Acquire() (bool, error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return false, err
	}
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(h)
		return false, nil
	}
	if err != nil {
		return false, err
	}
	held = h
	return true, nil
}
