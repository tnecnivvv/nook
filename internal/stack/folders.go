package stack

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"nook/internal/app"
)

// Root returns the folder that holds one subfolder per stack.
func Root() (string, error) {
	dir, err := app.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "stacks"), nil
}

// BrokenDir returns the folder that unreadable stack.json files are moved to.
func BrokenDir() (string, error) {
	dir, err := app.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "broken"), nil
}

func userDesktop() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
}

func publicDesktop() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_PublicDesktop, 0)
}

// sameDir compares two folder paths the way windows does, ignoring case.
func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func isShortcut(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".lnk" || ext == ".url"
}

// exists reports true for any error other than not found, so an unreadable name never counts as free.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// move moves a file and never replaces an existing one; copy-allowed lets it cross drives, for example to a desktop in onedrive on another drive.
func move(src, dst string) error {
	from, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_COPY_ALLOWED|windows.MOVEFILE_WRITE_THROUGH)
}
