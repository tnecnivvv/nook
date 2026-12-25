package app

import (
	"errors"

	"golang.org/x/sys/windows"
)

// AboveExplorer reports whether nook runs as administrator and explorer does not.
// Windows then blocks drops from explorer.
func AboveExplorer() (bool, error) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return false, nil
	}
	shell := windows.GetShellWindow()
	if shell == 0 {
		return false, errors.New("explorer is not running")
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(shell, &pid); err != nil {
		return false, err
	}
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false, err
	}
	defer func() { _ = windows.CloseHandle(p) }()
	var t windows.Token
	if err := windows.OpenProcessToken(p, windows.TOKEN_QUERY, &t); err != nil {
		return false, err
	}
	defer func() { _ = t.Close() }()
	return !t.IsElevated(), nil
}
