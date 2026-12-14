// Package target tells whether a shortcut still leads somewhere: to a file, a folder or an installed steam game.
package target

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// State says what is known about the target of a shortcut.
type State int

const (
	// Alive is a target that exists, or one nook cannot judge.
	Alive State = iota
	// NotInstalled is a steam game that is in none of steam's libraries.
	NotInstalled
	// Missing is a file or folder that is gone and that windows does not find elsewhere.
	Missing
)

// Scan checks shortcuts one after another and reads the list of steam's libraries only once; the zero Scan is ready to use.
type Scan struct {
	libs []string
	read bool
}

// Check returns the state of the shortcut file at path; it needs com on the calling thread and can take a second, because windows searches for a missing target.
func (s *Scan) Check(path string) State {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".lnk":
		to, err := win.LinkTarget(path)
		if err != nil {
			return Alive
		}
		return linkState(to, func() bool { return win.TargetMissing(path) })
	case ".url":
		data, err := os.ReadFile(path)
		if err != nil {
			return Alive
		}
		id, ok := steamID(urlOf(string(data)))
		if !ok {
			return Alive
		}
		if !s.read {
			s.libs, s.read = steamLibraries(), true
		}
		if uninstalled(s.libs, id, canJudge) {
			return NotInstalled
		}
	}
	return Alive
}

// linkState judges the target path of a .lnk file; search looks for a moved target and reports whether it is missing, and it runs only when nothing is at the path.
func linkState(to string, search func() bool) State {
	if !canJudge(to) {
		return Alive
	}
	if _, err := os.Stat(to); !errors.Is(err, fs.ErrNotExist) || !search() {
		return Alive
	}
	return Missing
}

// canJudge reports whether a missing file at path counts as gone: on a built in drive, and on a drive that is not there unless it is a network drive without its connection.
// Note: a usb disk that is not plugged in has no drive either, so its shortcuts count as dead until the first check after it is back.
func canJudge(path string) bool {
	vol := filepath.VolumeName(path)
	if len(vol) != 2 || vol[1] != ':' {
		return false
	}
	root, err := windows.UTF16PtrFromString(vol + `\`)
	if err != nil {
		return false
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED:
		return true
	case windows.DRIVE_NO_ROOT_DIR:
		return !win.IsNetworkDrive(vol)
	}
	return false
}
