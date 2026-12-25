package app

import (
	"errors"

	"golang.org/x/sys/windows"
)

// mutexName is per user session because of the local prefix.
const mutexName = `Local\Nook.SingleInstance`

// Acquire reports whether this is the only nook in the session.
// It stays the only one until release is called or the process ends.
func Acquire() (release func(), only bool, err error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, false, err
	}
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(h)
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return func() { _ = windows.CloseHandle(h) }, true, nil
}
